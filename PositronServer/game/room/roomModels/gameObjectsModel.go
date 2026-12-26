package roommodels

import (
	datatransferobjects "positron/game/dataTransferObjects"
	gameentities "positron/game/gameEntities"
	authorityschemas "positron/internal/authoritySchemas"
	"positron/util"
)

type GameObjectsModel struct {
	authoritySchemasAccessor *authorityschemas.AuthoritySchemasAccesor

	defaultEmptyObject    gameentities.GameObject
	defaultEmptyTransform gameentities.Tranform

	worldCache              []gameentities.GameObject
	flatObjectsContainer    []gameentities.GameObject
	flatTransformsContainer []gameentities.Tranform

	freedIds           []uint32
	lastId             uint32
	currntObjectsCount int

	addCache                   []gameentities.GameObject
	moveCache                  []gameentities.Tranform
	removeCache                []uint32
	transferCache              []uint32
	internallyRemovedObjectIds []uint32

	staticRetransmissionsPerTickLimit int
	staticScoreToRetransmitThrashold  int
	isRetransmissionForceDisabled     bool
}

type ReadOnlyGameObjectsModel interface {
	ThreadUnsafeGetObjectOwner(objectId uint32) (uint32, bool)
	ThreadUnsafeGetObjectOwnerAndAssetIndex(objectId uint32) (uint32, uint16, bool)
	ThreadUnsafeGetObjectGeneration(objectId uint32) (uint32, bool)
}

const (
	POSITION_DELTA_TO_SYNC = 0.05
	ROTATION_DELTA_TO_SYNC = 1.0
	ALLOCATION_CHUNK       = 128
)

func NewGameObjectsModel(rtLinmit, rtThrashold int, rtForceDisable bool, schemasAccessor *authorityschemas.AuthoritySchemasAccesor) *GameObjectsModel {
	return &GameObjectsModel{
		authoritySchemasAccessor:          schemasAccessor,
		defaultEmptyObject:                gameentities.GameObject{},
		defaultEmptyTransform:             gameentities.Tranform{},
		worldCache:                        make([]gameentities.GameObject, 32),
		flatObjectsContainer:              make([]gameentities.GameObject, 32),
		flatTransformsContainer:           make([]gameentities.Tranform, 32),
		freedIds:                          make([]uint32, 0, 32),
		lastId:                            0,
		currntObjectsCount:                0,
		addCache:                          make([]gameentities.GameObject, 0, 32),
		moveCache:                         make([]gameentities.Tranform, 0, 32),
		removeCache:                       make([]uint32, 0, 32),
		transferCache:                     make([]uint32, 0, 32),
		internallyRemovedObjectIds:        make([]uint32, 0, 32),
		staticRetransmissionsPerTickLimit: rtLinmit,
		staticScoreToRetransmitThrashold:  rtThrashold,
		isRetransmissionForceDisabled:     rtForceDisable,
	}
}

func (g *GameObjectsModel) GetGameObjects() []gameentities.GameObject {
	g.buildWorldCache()
	return g.worldCache
}

func (g *GameObjectsModel) GetModification() ([]gameentities.GameObject, []uint32, []uint32) {
	return g.addCache, g.removeCache, g.transferCache
}

func (g *GameObjectsModel) GetSpecificAddModification() []gameentities.GameObject {
	return g.addCache
}

func (g *GameObjectsModel) GetPositionMod() []gameentities.Tranform {
	return g.moveCache
}

func (g *GameObjectsModel) ResetTempBuffers() {
	g.addCache = g.addCache[:0]
	g.moveCache = g.moveCache[:0]
	g.removeCache = g.removeCache[:0]
	g.transferCache = g.transferCache[:0]
}

func (g *GameObjectsModel) MoveGameObjects(movingPacket *datatransferobjects.GameUnreliableTickPacket, actualHost, attemptorsTick uint32) {
	delta := movingPacket.GetMovedObjects()
	source := movingPacket.GetSourceClient()

	for i := range delta {
		position := delta[i]

		if position.GetObjectId() == 0 {
			continue
		}

		gameObjectCopy, exist := g.getObjectById(position.GetObjectId())

		if !exist {
			continue
		}

		scheman, isSchemaExists := g.authoritySchemasAccessor.GetPrefabAuthority(gameObjectCopy.GetAssetIndex())

		if !isSchemaExists {
			continue
		}

		if scheman.MoveAuthority == authorityschemas.PREFAB_MOVE_CLIENT && gameObjectCopy.GetOwnerId() != source {
			continue
		}

		if scheman.MoveAuthority == authorityschemas.PREFAB_MOVE_HOST && source != actualHost {
			continue
		}

		if gameObjectCopy.GetLastCreationOrRemoveTick() > attemptorsTick {
			continue
		}

		localTransformCopy := g.flatTransformsContainer[gameObjectCopy.GetId()]

		if util.PointsDistance(position.GetPosition(), gameObjectCopy.GetPosition()) > POSITION_DELTA_TO_SYNC ||
			util.RotationBetweenEulerAngles(position.GetRotation(), gameObjectCopy.GetRotation()) > ROTATION_DELTA_TO_SYNC {

			gameObjectCopy.Move(position.GetPosition(), position.GetRotation())
			localTransformCopy.Move(position.GetPosition(), position.GetRotation())
			localTransformCopy.ResetStaticScore()

			g.moveCache = append(g.moveCache, localTransformCopy)

			g.flatObjectsContainer[gameObjectCopy.GetId()] = gameObjectCopy
			g.flatTransformsContainer[localTransformCopy.GetObjectId()] = localTransformCopy
		}
	}
}

func (g *GameObjectsModel) EvaluateStaticScore() {
	if g.isRetransmissionForceDisabled {
		return
	}

	for i := range g.flatTransformsContainer {

		if g.flatTransformsContainer[i].GetObjectId() == 0 {
			continue
		}

		transform := g.flatTransformsContainer[i]
		transform.EvaluateStaticScore()
		g.flatTransformsContainer[i] = transform
	}
}

func (g *GameObjectsModel) StickStaticsToMoveDelta() {
	if g.isRetransmissionForceDisabled {
		return
	}

	stickedAmount := 0

	for i := range g.flatTransformsContainer {
		transform := g.flatTransformsContainer[i]

		if transform.GetObjectId() == 0 {
			continue
		}

		if transform.GetStaticScore() >= g.staticScoreToRetransmitThrashold {
			transform.ResetStaticScore()
			g.flatTransformsContainer[i] = transform

			g.moveCache = append(g.moveCache, transform)

			stickedAmount++
		}

		if stickedAmount >= g.staticRetransmissionsPerTickLimit {
			break
		}
	}
}

func (g *GameObjectsModel) AddGameObject(gameObject gameentities.GameObject, attemptor, actualHost, currentTick uint32) {
	objectAssetId := gameObject.GetAssetIndex()
	schema, exists := g.authoritySchemasAccessor.GetPrefabAuthority(objectAssetId)

	if !exists {
		return
	}

	if schema.SpawnAuthoruty == authorityschemas.PREFAB_SPAWN_HOST && attemptor != actualHost {
		return
	}

	id := g.generateId()
	gameObject.SetIdAndOnwer(id, attemptor)
	gameObject.SetRecentTick(currentTick)
	g.allocateChunkIfNeed(id)

	g.flatObjectsContainer[id] = gameObject

	transform := gameentities.NewTransform(gameObject)
	transform.Move(gameObject.GetPosition(), gameObject.GetRotation())
	g.flatTransformsContainer[id] = transform

	g.addCache = append(g.addCache, gameObject)

	g.currntObjectsCount++
}

func (g *GameObjectsModel) TryRemoveGameObject(id, attemptor, actualHost, currentTick uint32) bool {
	object, exist := g.getObjectById(id)

	if !exist {
		return false
	}

	if object.GetLastCreationOrRemoveTick() > currentTick {
		return false
	}

	objectAssetId := object.GetAssetIndex()
	schema, _ := g.authoritySchemasAccessor.GetPrefabAuthority(objectAssetId)
	destroyAuthority := schema.DestroyAuthority

	if destroyAuthority == authorityschemas.PREFAB_DESTROY_HOST && attemptor != actualHost {
		return false
	}

	if destroyAuthority == authorityschemas.PREFAB_DESTROY_OWNER && object.GetOwnerId() != attemptor {
		return false
	}

	g.unsafeRemoveObject(id, currentTick)

	return true
}

func (g *GameObjectsModel) ProcessObjectsOwnedByDisconnectedPeer(clientId, actualHost, currTick uint32) []uint32 {
	g.internallyRemovedObjectIds = g.internallyRemovedObjectIds[:0]

	for i := range g.flatObjectsContainer {
		if g.flatObjectsContainer[i].GetId() == 0 {
			continue
		}

		gameObject := g.flatObjectsContainer[i]

		if gameObject.GetOwnerId() == clientId {
			schema, _ := g.authoritySchemasAccessor.GetPrefabAuthority(gameObject.GetAssetIndex())

			if schema.DoDestroyAfterOwnerQuit {
				g.unsafeRemoveObject(gameObject.GetId(), currTick)
				g.internallyRemovedObjectIds = append(g.internallyRemovedObjectIds, gameObject.GetId())
			} else {
				gameObject.SetIdAndOnwer(gameObject.GetId(), actualHost)
				g.addToTempTransferAndWriteCont(gameObject, actualHost)
			}
		}
	}

	return g.internallyRemovedObjectIds
}

func (g *GameObjectsModel) TransferObjectsOwnershipToTargetClient(requestedTransfer []uint32, newOwner, actualHost, requesterTick uint32) {
	for i := range requestedTransfer {
		requestedId := requestedTransfer[i]

		if int(requestedId) >= len(g.flatObjectsContainer) {
			continue
		}

		requestedObject := g.flatObjectsContainer[requestedId]

		if requestedObject.GetId() == 0 {
			continue
		}

		if requestedObject.GetLastCreationOrRemoveTick() > requesterTick {
			continue
		}

		if requestedObject.GetOwnerId() == newOwner {
			continue
		}

		authority, _ := g.authoritySchemasAccessor.GetPrefabAuthority(requestedObject.GetAssetIndex())

		if authority.OwnershipTransferAuthority == authorityschemas.PREFAB_OWNERSHIP_TRANSFER_FORBIDDEN {
			continue
		}

		if authority.OwnershipTransferAuthority == authorityschemas.PREFAB_OWNERSHIP_TRANSFER_HOST && newOwner != actualHost {
			continue
		}

		requestedObject.SetIdAndOnwer(requestedObject.GetId(), newOwner)
		g.addToTempTransferAndWriteCont(requestedObject, newOwner)
	}
}

func (g *GameObjectsModel) ThreadUnsafeGetObjectOwner(objectId uint32) (uint32, bool) {
	if int64(objectId) >= int64(len(g.flatObjectsContainer)) {
		return 0, false
	}

	obj := g.flatObjectsContainer[objectId]

	if obj.GetId() == 0 {
		return 0, false
	}

	return obj.GetOwnerId(), true
}

func (g *GameObjectsModel) ThreadUnsafeGetObjectOwnerAndAssetIndex(objectId uint32) (uint32, uint16, bool) {
	if int64(objectId) >= int64(len(g.flatObjectsContainer)) {
		return 0, 0, false
	}

	obj := g.flatObjectsContainer[objectId]

	if obj.GetId() == 0 {
		return 0, 0, false
	}

	return obj.GetOwnerId(), obj.GetAssetIndex(), true
}

func (g *GameObjectsModel) ThreadUnsafeGetObjectGeneration(objectId uint32) (uint32, bool) {
	if int64(objectId) >= int64(len(g.flatObjectsContainer)) {
		return 0, false
	}

	obj := g.flatObjectsContainer[objectId]

	if obj.GetId() == 0 {
		return 0, false
	}

	return obj.GetLastCreationOrRemoveTick(), true
}

func (g *GameObjectsModel) addToTempTransferAndWriteCont(obj gameentities.GameObject, newOwner uint32) {
	g.transferCache = append(g.transferCache, newOwner)
	g.transferCache = append(g.transferCache, obj.GetId())

	g.flatObjectsContainer[obj.GetId()] = obj
}

func (g *GameObjectsModel) generateId() uint32 {
	var id uint32

	if len(g.freedIds) != 0 {
		id = g.freedIds[len(g.freedIds)-1]
		g.freedIds = g.freedIds[:len(g.freedIds)-1]
	} else {
		g.lastId++
		id = g.lastId
	}

	return id
}

func (g *GameObjectsModel) allocateChunkIfNeed(id uint32) {
	if int64(id) >= int64(len(g.flatObjectsContainer)) {
		g.flatObjectsContainer = append(g.flatObjectsContainer, make([]gameentities.GameObject, ALLOCATION_CHUNK)...)
		g.flatTransformsContainer = append(g.flatTransformsContainer, make([]gameentities.Tranform, ALLOCATION_CHUNK)...)
	}
}

func (g *GameObjectsModel) getObjectById(id uint32) (gameentities.GameObject, bool) {
	if int64(id) >= int64(len(g.flatObjectsContainer)) {
		return g.defaultEmptyObject, false
	}

	if g.flatObjectsContainer[id].GetId() == 0 {
		return g.defaultEmptyObject, false
	}

	return g.flatObjectsContainer[id], true
}

func (g *GameObjectsModel) buildWorldCache() {
	clear(g.worldCache)
	g.worldCache = g.worldCache[:0]

	for i := range g.flatObjectsContainer {
		obj := g.flatObjectsContainer[i]

		if obj.GetId() != 0 {
			g.worldCache = append(g.worldCache, obj)
		}
	}
}

func (g *GameObjectsModel) unsafeRemoveObject(id, currentTick uint32) {
	g.removeCache = append(g.removeCache, id)
	g.freedIds = append(g.freedIds, id)

	g.defaultEmptyObject.SetRecentTick(currentTick)
	g.defaultEmptyTransform.UpdateLastTick(currentTick)

	g.flatObjectsContainer[id] = g.defaultEmptyObject
	g.flatTransformsContainer[id] = g.defaultEmptyTransform

	g.currntObjectsCount--
}
