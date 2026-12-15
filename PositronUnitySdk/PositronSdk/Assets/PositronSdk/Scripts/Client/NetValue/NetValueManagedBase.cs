using Positron.Client.Interfaces;
using Positron.Client.Mono;
using Positron.Client.Room.Models.Interfaces;
using System;
using UnityEngine;

namespace Positron.Client.NetValues
{
    public abstract class NetValueManagedBase<T> : INetValueManaged where T : struct
    {
        private PositronNetworkIdentity _carrier;
        private INetValuesNotifiable _model;

        private uint _flatArrayDescriptor;
        private bool _predictable;
        
        protected T _value;

        public bool IsFullyInited { get; private set; }
        public NetValueAuthority Authority { get; private set; }
        public T Value
        {
            get
            {
                return _value;
            }

            set
            {
                if(Authority == NetValueAuthority.Host && !_predictable && PositronFacade.World.LocalClientId != PositronFacade.World.HostId) // old authority can brake current model
                {
                    Debug.LogError("Attempt access non-predictable host value not being a host");
                    return;
                }

                if (!_carrier.IsMine && PositronFacade.World.LocalClientId != PositronFacade.World.HostId) // old authority can brake current model
                {
                    Debug.LogError("Attempt to change non-predictable foreign value not being a host");
                    return;
                }

                //TODO: Rewrite to actual

                _value = value;

                _model?.NotifyNetValueChanged(this, _flatArrayDescriptor);
                changed?.Invoke();
            }
        }

        public event Action changed;

        public void MarkInited(uint flatArrayIdDescriptor, INetValuesNotifiable model)
        {
            _flatArrayDescriptor = flatArrayIdDescriptor;
            _model = model;
            IsFullyInited = true;
        }

        public void BindNetworkObject(PositronNetworkIdentity identity, bool predictable, NetValueAuthority authority)
        {
            _carrier = identity;
            _predictable = predictable;
            Authority = authority;
        }

        public int SerializeSelfTo(Span<byte> container, IPositronSerializer serializer) => OnSerialize(container, serializer);
        public void DeserializeSelfFrom(ReadOnlyMemory<byte> container, IPositronSerializer serializer)
        {
            OnDeserialize(container, serializer);
            changed?.Invoke();
        }

        public override string ToString()
        {
            return _value.ToString();
        }

        public abstract int OnSerialize(Span<byte> container, IPositronSerializer serializer);
        public abstract void OnDeserialize(ReadOnlyMemory<byte> container, IPositronSerializer serializer);
    }
}