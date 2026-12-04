using Positron.BytesArena;
using Positron.Client.ConstantHolders;
using Positron.Client.GameEntities;
using Positron.Client.Mono;
using Positron.Client.Room.Models.Interfaces;
using Positron.Client.Room.MonitorData;
using Positron.Client.Rpc;
using Positron.Client.Settings;
using Positron.NetworkIoAPI;
using Positron.Utility;
using System;
using System.Buffers.Binary;
using System.Collections.Generic;
using UnityEngine;

namespace Positron.Client.Room.Models
{
    public sealed class RpcsModel : IDisposable, ISendOnlyRpcModel
    {
        private uint _selfClientId;

        private readonly PooledDynamicArraySegment<RpcCall> _currentCallBuffer = new(128);
        private readonly List<DellayedCallKvp<ushort, DellayedCall>> _dellayedCalls = new(24);
        private readonly Queue<DellayedCall> _resendQueue = new(24);

        private readonly Dictionary<IRpcTarget, PositronNetworkIdentity> _rpcToObj = new(256);
        private readonly List<IRpcTarget> _dyingObjectsKeysToSanetize = new(256);
        private readonly Dictionary<ulong, ushort> _hashToIdx = new(256);
        private readonly ulong[] _idxToHash;

        private readonly TransientArena _incomingDataArena = new();
        private readonly TransientArena _outgoingDataArena = new();

        private readonly byte[] _flag = new byte[1];
        private readonly byte[] _creationIdSection = new byte[2];

        private IReadOnlyGameObjectsModel _gameObjectsModel;

        private const byte INVALID_RPC_CODE = 0xFF;

        public bool IsInRollbufferMode { get; private set; }

        public RpcsModel(PositronSettings settings) 
        {
            _idxToHash = new ulong[settings.RpcMethodsNames.Length];

            for (int i = 0; i < settings.RpcMethodsNames.Length; i++)
            {
                ulong nameHash = settings.RpcMethodsNames[i];

                _hashToIdx.Add(nameHash, (ushort)i);
                _idxToHash[i] = nameHash;
            }
        }

        public void Dispose()
        {
            _selfClientId = 0;
            _currentCallBuffer.Dispose();

            TryUnsubGameObjectCallbacks();
        }

        public void Init(uint selfClientId, IReadOnlyGameObjectsModel objectsMode)
        {
            TryUnsubGameObjectCallbacks();

            _selfClientId = selfClientId;
            _gameObjectsModel = objectsMode;

            _gameObjectsModel.localObjectGoingRemove += OnObjectRemoveLocal;
            _gameObjectsModel.networkObjectDestructed += SanetizeDyingObjectsReverseMapping;
            _gameObjectsModel.localObjectRemotelyInitedSuccessfully += OnLocalTargetInitedSuccesfully;
        }

        public void SetRollBufferMode(bool mode)
        {
            IsInRollbufferMode = mode;
        }

        public void ProcessServerRpcEvents(ArraySegment<RpcCall> calls, ReadOnlyMemory<byte> arena)
        {
            _incomingDataArena.CloneFrom(arena);

            foreach (RpcCall call in calls)
            {
                Call(call);
            }
        }

        public void SendRpcToServer(IRpcTarget obj, GameObject bindedGameObject, ulong methodName, uint specifiedTargetClient, bool hasSpecifiedTarget, RpcTargets targets, PositronNetworkWriter writer)
        {
            if (!_rpcToObj.TryGetValue(obj, out PositronNetworkIdentity identity))
            {
                identity = bindedGameObject.GetComponent<PositronNetworkIdentity>();
                _rpcToObj.Add(obj, identity);
            }

            if (!identity.IsMine && _selfClientId != PositronFacade.World.HostId) // this would be deprecated while integrating schemas !
            {
                PositronFacade.NetworkIoPool.PutWriter(writer);
                throw new UnauthorizedAccessException("Can`t call rpc`s on foreign objects not being a host!");
            }

            if (!identity.IsObjectFullyAvailable)
            {
                PositronFacade.NetworkIoPool.PutWriter(writer);
                throw new Exception("Unable to call RPC while object is not available yet. are you trying Awake method? Thats BAD! Use INetworkAwakeble / INetworkDestructable instead");
            }

            bool needToWriteCreationId = false;
            int len = 0;

            _flag[0] = 0;
            _creationIdSection[0] = 0;
            _creationIdSection[1] = 0;

            if (!identity.IsFullyInitialized)
            {
                if (_gameObjectsModel.HasObjectInCreationDeltaNow(identity.ConstantCreationId))
                {
                    needToWriteCreationId = true;

                    _flag[0] = 1;
                    BinaryPrimitives.WriteUInt16BigEndian(_creationIdSection, identity.ConstantCreationId);
                }
                else
                {
                    _dellayedCalls.Add
                        (
                            new
                            (
                                identity.ConstantCreationId, 
                                new(obj, bindedGameObject, methodName, specifiedTargetClient, hasSpecifiedTarget, targets, writer)
                            )
                        );

                    return;
                }
            }

            int ptr = _outgoingDataArena.Alloc(_flag, out int _);
            len++;

            if (needToWriteCreationId)
            {
                _outgoingDataArena.Alloc(_creationIdSection, out int _);
                len += 2;
            }

            _outgoingDataArena.Alloc(writer.Data, out int customLen);
            len += customLen;

            PositronFacade.NetworkIoPool.PutWriter(writer);

            RpcCall rpcCallMeta = new();
            rpcCallMeta.ArenaPtr = (uint)ptr;
            rpcCallMeta.ArenaLen = (uint)len;
            rpcCallMeta.TargetClientId = hasSpecifiedTarget ? specifiedTargetClient : _selfClientId;
            rpcCallMeta.ObjectId = identity.ObjectId;
            rpcCallMeta.MethodId = _hashToIdx[methodName];
            rpcCallMeta.SubObjectId = identity.SubObjectId;
            rpcCallMeta.Type = (byte)targets;

            _currentCallBuffer.Add(rpcCallMeta);
        }

        public void SanetizeMappingOnLeaveRoom()
        {
            _dyingObjectsKeysToSanetize.Clear();
            _rpcToObj.Clear();
            _dellayedCalls.Clear();
            _currentCallBuffer.Clear();

            ClearDelta();
        }

        public RpcsModelData CollectMonitorData() => new(_currentCallBuffer.Count, _dellayedCalls.Count, _rpcToObj.Count, 
                                                         _outgoingDataArena.EndOffset, _incomingDataArena.EndOffset);

        private void TryUnsubGameObjectCallbacks()
        {
            if (_gameObjectsModel == null)
            {
                return;
            }

            _gameObjectsModel.localObjectGoingRemove -= OnObjectRemoveLocal;
            _gameObjectsModel.networkObjectDestructed -= SanetizeDyingObjectsReverseMapping;
            _gameObjectsModel.localObjectRemotelyInitedSuccessfully -= OnLocalTargetInitedSuccesfully;
        }

        private void OnObjectRemoveLocal(PositronNetworkIdentity identity)
        {
            SanetizeDellayCalls(identity);
            SanetizeDyingObjectsReverseMapping(identity);
        }

        private void SanetizeDellayCalls(PositronNetworkIdentity identity)
        {
            ushort targetIdentityId = identity.ConstantCreationId;

            for (int i = _dellayedCalls.Count - 1; i >= 0; i--)
            {
                DellayedCallKvp<ushort, DellayedCall> kvp = _dellayedCalls[i];

                if (kvp.Key == targetIdentityId)
                {
                    PositronNetworkWriter w = kvp.Value.Writer;
                    PositronFacade.NetworkIoPool.PutWriter(w);

                    _dellayedCalls.RemoveAt(i);
                }
            }
        }

        private void SanetizeDyingObjectsReverseMapping(PositronNetworkIdentity identity)
        {
            if (identity == null)
            {
                return;
            }

            _dyingObjectsKeysToSanetize.Clear();

            foreach (KeyValuePair<IRpcTarget, PositronNetworkIdentity> kvp in _rpcToObj)
            {
                PositronNetworkIdentity v = kvp.Value;

                if (v == null)
                {
                    continue;
                }

                if ((v.IsFullyInitialized && v.ObjectId == identity.ObjectId && v.CreationId == 0) || 
                    (!v.IsFullyInitialized && v.CreationId == identity.CreationId && v.CreationId != 0))
                {
                    _dyingObjectsKeysToSanetize.Add(kvp.Key);
                }
            }

            foreach (IRpcTarget trg in _dyingObjectsKeysToSanetize)
            {
                _rpcToObj.Remove(trg);
            }

            _dyingObjectsKeysToSanetize.Clear();
        }

        private void OnLocalTargetInitedSuccesfully(PositronNetworkIdentity creationId)
        {
            ushort targetIdentityId = creationId.ConstantCreationId;

            for (int i = 0; i < _dellayedCalls.Count; i++)
            {
                DellayedCallKvp<ushort, DellayedCall> kvp = _dellayedCalls[i];

                if (kvp.Key == targetIdentityId)
                {
                    _dellayedCalls.RemoveAt(i);
                    i--;

                    DellayedCall call = kvp.Value;
                    _resendQueue.Enqueue(call);
                }
            }

            while (_resendQueue.Count > 0)
            {
                DellayedCall call = _resendQueue.Dequeue();

                try
                {
                    SendRpcToServer
                    (
                        call.Obj,
                        call.BindedGameObject,
                        call.MethodName,
                        call.SpecifiedTargetClient,
                        call.HasSpecifiedTarget,
                        call.Targets,
                        call.Writer
                    );
                }
                catch (Exception ex)
                {
                    Debug.LogException(ex);
                }
            }
        }

        private void Call(RpcCall call)
        {
            if (call.Type == INVALID_RPC_CODE)
            {
                return;
            }

            RpcTargets target = (RpcTargets)call.Type;

            if (target == RpcTargets.RPC_ALL || target == RpcTargets.RPC_ALL_CACHED || target == RpcTargets.RPC_OTHERS || target == RpcTargets.RPC_OTHERS_CACHED)
            {
                RouteRpcWide(call);
            }
            else if (target == RpcTargets.RPC_TARGET || target == RpcTargets.RPC_HOST_COMMAND)
            {
                RouteRpcTarget(call, target == RpcTargets.RPC_HOST_COMMAND);
            }
            else
            {
                throw new ArgumentException($"Unsupported target {target}");
            }
        }

        private void RouteRpcWide(RpcCall call)
        {
            uint excludingTargetClient = call.TargetClientId;

            if (excludingTargetClient == _selfClientId)
            {
                return;
            }

            CallRpcLocal(call);
        }

        private void RouteRpcTarget(RpcCall call, bool isHostCommand)
        {
            if (!isHostCommand && call.TargetClientId != _selfClientId)
            {
                return;
            }

            if(isHostCommand && _selfClientId != PositronFacade.World.HostId)
            {
                return;
            }

            CallRpcLocal(call);
        }

        private void CallRpcLocal(RpcCall call)
        {
            PositronNetworkReader reader = PositronFacade.NetworkIoPool.GetReader();
            ReadOnlySpan<byte> data = _incomingDataArena.Read(call.ArenaPtr, call.ArenaLen);
            reader.AllocFrom(data);

            PositronNetworkIdentity identity = _gameObjectsModel.GetObjectByIds(call.ObjectId, call.SubObjectId);

            if (identity == null)
            {
                PositronFacade.NetworkIoPool.PutReader(reader);
                return;
            }

            IRpcTarget[] observedTargets = identity.GetObservedRpcTargets();
            ulong nameHash = _idxToHash[call.MethodId];
            bool founded = false;

            foreach (IRpcTarget rpcTarget in observedTargets)
            {
                if (rpcTarget == null)
                {
                    continue;
                }

                if (rpcTarget.IsSuitableTargetFor(nameHash))
                {
                    rpcTarget.Call(nameHash, reader);
                    founded = true;
                    break;
                }
            }

            if (!founded)
            {
                PositronFacade.NetworkIoPool.PutReader(reader);
                Debug.LogError($"Critical positron error -> unable to find any rpc at object {identity}", identity.gameObject);
            }
        }

        public ArraySegment<RpcCall> GetCurrentDelta() => _currentCallBuffer.ToArray();
        public ReadOnlySpan<byte> GetArena() => _outgoingDataArena.Data;
        public void ClearDelta()
        {
            _outgoingDataArena.Flush();
            _currentCallBuffer.Clear();
        }

        private struct DellayedCall
        {
            public IRpcTarget Obj;
            public GameObject BindedGameObject;
            public ulong MethodName;
            public uint SpecifiedTargetClient;
            public bool HasSpecifiedTarget;
            public RpcTargets Targets;
            public PositronNetworkWriter Writer;

            public DellayedCall(IRpcTarget obj, GameObject bindedGameObject, ulong methodName, uint specifiedTargetClient, bool hasSpecifiedTarget, RpcTargets targets, PositronNetworkWriter writer)
            {
                Obj = obj;
                BindedGameObject = bindedGameObject;
                MethodName = methodName;
                SpecifiedTargetClient = specifiedTargetClient;
                HasSpecifiedTarget = hasSpecifiedTarget;
                Targets = targets;
                Writer = writer;
            }
        }

        private struct DellayedCallKvp<K, V> where K : struct where V : struct
        {
            public K Key { get; private set; }
            public V Value { get; private set; }

            public DellayedCallKvp(K key, V value)
            {
                Key = key;
                Value = value;
            }
        }
    }
}