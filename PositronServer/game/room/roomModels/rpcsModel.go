package roommodels

import (
	"log"
	gameentities "positron/game/gameEntities"
	eventtypes "positron/game/gameHandlers/eventTypes"
	"positron/internal/arena"
	authorityschemas "positron/internal/authoritySchemas"
)

type RpcsModel struct {
	gameObjectsModel        ReadOnlyGameObjectsModel
	authoritySchemaAccessor *authorityschemas.AuthoritySchemasAccesor

	cachedRpcs               []gameentities.RpcCall
	cachedRpcsTransientArena *arena.TransientArena

	callBuffer               []gameentities.RpcCall
	callBufferTransientArena *arena.TransientArena

	incomingCallBufferTransientArena *arena.TransientArena
}

func NewRpcsModel(gameObjectsModel ReadOnlyGameObjectsModel, schemaAccessor *authorityschemas.AuthoritySchemasAccesor) *RpcsModel {
	return &RpcsModel{
		gameObjectsModel:                 gameObjectsModel,
		authoritySchemaAccessor:          schemaAccessor,
		cachedRpcs:                       make([]gameentities.RpcCall, 0, 16),
		cachedRpcsTransientArena:         arena.NewTransfientArena(),
		callBuffer:                       make([]gameentities.RpcCall, 0, 16),
		callBufferTransientArena:         arena.NewTransfientArena(),
		incomingCallBufferTransientArena: arena.NewTransfientArena(),
	}
}

func (r *RpcsModel) GetCachedRpcs() ([]gameentities.RpcCall, []byte) {
	return r.cachedRpcs, r.cachedRpcsTransientArena.ReadAll()
}

func (r *RpcsModel) GetCurrentCallBuffer() ([]gameentities.RpcCall, []byte) {
	return r.callBuffer, r.callBufferTransientArena.ReadAll()
}

func (r *RpcsModel) ResetTempBuffers() {
	r.callBufferTransientArena.Flush()
	r.callBuffer = r.callBuffer[:0]
}

func (r *RpcsModel) PutTransientDataIncoming(data []byte) {
	r.incomingCallBufferTransientArena.Flush()
	r.incomingCallBufferTransientArena.CloneFrom(data)
}

func (r *RpcsModel) Call(call gameentities.RpcCall, gameObjectsAddMod []gameentities.GameObject, attemptorId, actualHost, attemptorsTick uint32) {
	owner, isExists := r.gameObjectsModel.ThreadUnsafeGetObjectOwner(call.GetObjectId())

	if isExists && (owner != attemptorId && actualHost != attemptorId) {
		return
	}

	schema, isSchemaExists := r.authoritySchemaAccessor.GetRpcAuthority(call.GetMethodId())

	if !isSchemaExists {
		return
	}

	if schema.RpcSource == eventtypes.RPC_SOURCE_OWNER && attemptorId != owner {
		return
	}

	if schema.RpcSource == eventtypes.RPC_SOURCE_HOST && attemptorId != actualHost {
		return
	}

	generation, _ := r.gameObjectsModel.ThreadUnsafeGetObjectGeneration(call.GetObjectId())

	if generation > attemptorsTick {
		return
	}

	incomingRawPayload, err := r.incomingCallBufferTransientArena.Read(call.GetDescriptors())

	if err != nil {
		log.Printf("Unable to call rpc due to memory error %v", err)
		return
	}

	isCallForFreshObject, creationId, payload, isCanBeRead := gameentities.DeconstructRpc(incomingRawPayload)

	if !isCanBeRead || (!isCallForFreshObject && !isExists) {
		return
	}

	incomingDataLen := uint32(len(payload))
	resolvedObjectId := uint32(0)
	resolveWasSucceded := false

	if isCallForFreshObject {
		for i := range gameObjectsAddMod {
			if gameObjectsAddMod[i].GetCreationId() == creationId && gameObjectsAddMod[i].GetOwnerId() == attemptorId {
				resolvedObjectId = gameObjectsAddMod[i].GetId()
				call.SetObjectId(resolvedObjectId)
				resolveWasSucceded = true

				break
			}
		}
	}

	if isCallForFreshObject && !resolveWasSucceded {
		return
	}

	if isCallForFreshObject {
		ownerAfterResolve, isExistsAfterResolve := r.gameObjectsModel.ThreadUnsafeGetObjectOwner(resolvedObjectId)

		if !isExistsAfterResolve || (ownerAfterResolve != attemptorId && actualHost != attemptorId) {
			return
		}
	}

	deltaPtr := r.callBufferTransientArena.Alloc(payload)
	call.SetDescriptors(deltaPtr, incomingDataLen)

	r.callBuffer = append(r.callBuffer, call)

	target := schema.RpcTarget

	if target == eventtypes.RPC_ALL_CACHED || target == eventtypes.RPC_OTHERS_CACHED {
		cachePtr := r.cachedRpcsTransientArena.Alloc(payload)
		call.SetDescriptors(cachePtr, incomingDataLen)

		r.cachedRpcs = append(r.cachedRpcs, call)
	}
}

func (r *RpcsModel) SanetizeBufferedCalls(objId uint32) {
	for i := range r.cachedRpcs {
		rpc := r.cachedRpcs[i]

		if rpc.GetObjectId() == objId {
			rpc.MarkRpcInvalid()
			r.cachedRpcs[i] = rpc
		}
	}
}
