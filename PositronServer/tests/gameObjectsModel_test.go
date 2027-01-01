package tests

import (
	"log"
	datatransferobjects "positron/game/dataTransferObjects"
	gameentities "positron/game/gameEntities"
	roommodels "positron/game/room/roomModels"
	authorityschemas "positron/internal/authoritySchemas"
	"testing"
)

func ConstructWorkingAccessorWithMockData() *authorityschemas.AuthoritySchemasAccesor {
	mockJson := `
	{
		"_prefabsAuthoritySchemas":[
			{
				"_spawnAuthority": 0,
				"_destroyAuthority": 0,
				"_ownershipAuthority":2,
				"_prefabMoveAuthority":0,
				"_doDestroyAfterOwnerQuit":false
			},
			
			{
				"_spawnAuthority": 0,
				"_destroyAuthority": 0,
				"_ownershipAuthority":2,
				"_prefabMoveAuthority":0,
				"_doDestroyAfterOwnerQuit":true
			}
		],
		
		"_netValuesAuthoritySchemas":[
			{
				"_netValuesOfObject":[
					{"_auhority":2},
					{"_auhority":1},
					{"_auhority":0}
				]
			}
		],
		
		"_rpcAuthoritySchema":[
			{"_isUsed":true,"_rpcTarget":0,"_rpcSource":0}, 
			{"_isUsed":true,"_rpcTarget":0,"_rpcSource":1},
			{"_isUsed":true,"_rpcTarget":0,"_rpcSource":2},

			{"_isUsed":true,"_rpcTarget":0,"_rpcSource":0},
			{"_isUsed":true,"_rpcTarget":1,"_rpcSource":0},
			{"_isUsed":true,"_rpcTarget":2,"_rpcSource":0},
			{"_isUsed":true,"_rpcTarget":3,"_rpcSource":0},
			{"_isUsed":true,"_rpcTarget":4,"_rpcSource":0},
			{"_isUsed":true,"_rpcTarget":5,"_rpcSource":0},
			{"_isUsed":true,"_rpcTarget":6,"_rpcSource":0},

			{"_isUsed":true,"_rpcTarget":255,"_rpcSource":0}
		]
	}`

	accesor := authorityschemas.NewAuthoritySchemasAccesor()
	accesor.ParseJson([]byte(mockJson))

	return accesor
}

func TestGetGameObjects(t *testing.T) {
	model := roommodels.NewGameObjectsModel(50, 30, false, ConstructWorkingAccessorWithMockData())
	model.AddGameObject(gameentities.NewGameObject(0, 1, 0, 0, gameentities.NewVector(0, 0, 0), gameentities.NewVector(0, 0, 0)), 1, 0, 0)
	objs := model.GetGameObjects()

	add, _, _ := model.GetModification()

	if len(objs) != 1 || len(add) != 1 {
		t.Errorf("not length matches %v %v", len(objs), len(add))
	}

	model.ResetTempBuffers()
	add, _, _ = model.GetModification()

	if len(add) != 0 {
		t.Error("Reset fault")
	}
}

func TestModifications(t *testing.T) {
	model := roommodels.NewGameObjectsModel(50, 30, false, ConstructWorkingAccessorWithMockData())
	model.AddGameObject(gameentities.NewGameObject(0, 1, 0, 0, gameentities.NewVector(0, 0, 0), gameentities.NewVector(0, 0, 0)), 1, 0, 0) //1
	model.AddGameObject(gameentities.NewGameObject(0, 1, 0, 0, gameentities.NewVector(0, 1, 0), gameentities.NewVector(0, 1, 0)), 1, 0, 0) //2

	persistent := model.GetGameObjects()

	if len(persistent) != 2 || persistent[0].GetId() != 1 || persistent[1].GetId() != 2 || persistent[0].GetOwnerId() != 1 || persistent[1].GetOwnerId() != 1 {
		t.Error("Persistance failed")

		for i := range persistent {
			log.Println(persistent[i].GetId(), persistent[i].GetOwnerId())
		}
	}

	model.TryRemoveGameObject(1, 1, 0, 1)
	model.ProcessObjectsOwnedByDisconnectedPeer(1, 0, 1)

	add, remove, transfer := model.GetModification()

	if len(add) != 2 {
		t.Errorf("add len %v", len(add))
	} else if add[0].GetId() != 1 || add[1].GetId() != 2 || add[0].GetOwnerId() != 1 || add[1].GetOwnerId() != 1 {
		t.Error("data corruption")

		for i := range add {
			log.Println(add[i].GetId(), add[i].GetOwnerId())
		}
	}

	if len(remove) != 1 {
		t.Error("remove len")
	} else if remove[0] != 1 {
		t.Error("removed wronmg object")
	}

	if len(transfer) != 2 {
		t.Error("transfer len")
	} else if transfer[0] != 0 || transfer[1] != 2 {
		t.Error("Tranfered wrong object")
	} else if len(model.GetGameObjects()) != 1 || model.GetGameObjects()[0].GetId() != 2 || model.GetGameObjects()[0].GetOwnerId() != 0 || model.GetGameObjects()[0].GetCreationId() != 0 || model.GetGameObjects()[0].GetAssetIndex() != 0 {
		t.Error("Wrong content of model")
	}

	pos := model.GetGameObjects()[0].GetPosition()
	rot := model.GetGameObjects()[0].GetRotation()

	if pos.GetX() != 0 || pos.GetY() != 1 || pos.GetZ() != 0 || rot.GetX() != 0 || rot.GetY() != 1 || rot.GetZ() != 0 {
		t.Error("position corrupted")
	}
}

func TestRemoveWithHostAuthority(t *testing.T) {
	model := roommodels.NewGameObjectsModel(50, 30, false, ConstructWorkingAccessorWithMockData())
	model.AddGameObject(gameentities.NewGameObject(0, 1, 0, 0, gameentities.NewVector(0, 0, 0), gameentities.NewVector(0, 0, 0)), 1, 0, 0) //1
	model.AddGameObject(gameentities.NewGameObject(0, 1, 0, 0, gameentities.NewVector(0, 1, 0), gameentities.NewVector(0, 1, 0)), 1, 0, 0) //2
	model.ResetTempBuffers()

	wasRemoved := model.TryRemoveGameObject(2, 4, 4, 1)
	_, r, _ := model.GetModification()

	if !wasRemoved || len(r) != 1 || r[0] != 2 {
		t.Error("Not enought authority!")
	}
}

func TestCyclicMod(t *testing.T) {
	model := roommodels.NewGameObjectsModel(50, 30, false, ConstructWorkingAccessorWithMockData())

	for range 10 {
		model.AddGameObject(gameentities.NewGameObject(0, 1, 0, 0, gameentities.NewVector(0, 0, 0), gameentities.NewVector(0, 0, 0)), 1, 0, 0)

		add, _, _ := model.GetModification()

		if len(add) != 1 {
			t.Error("Reset fault")
		}

		model.ResetTempBuffers()
	}

	if len(model.GetGameObjects()) != 10 {
		t.Error("not all stored")
	}
}

func TestMove(t *testing.T) {
	doTestMove(t, 1, 0, 1)
}

func TestMoveWithHostAuthority(t *testing.T) {
	doTestMove(t, 2, 2, 0)
}

func doTestMove(t *testing.T, source, host uint32, expectedLen int) {
	model := roommodels.NewGameObjectsModel(50, 30, false, ConstructWorkingAccessorWithMockData())
	model.AddGameObject(gameentities.NewGameObject(0, 1, 0, 0, gameentities.NewVector(0, 0, 0), gameentities.NewVector(0, 0, 0)), 1, 0, 0)

	move := make([]gameentities.Tranform, 0)
	move = append(move, gameentities.NewTransform(gameentities.NewGameObject(1, 1, 0, 3, gameentities.NewVector(1, 1, 1), gameentities.NewVector(1, 1, 1))))

	movePacket := datatransferobjects.NewGameUnreliableTickPacket(0, move, source)
	model.MoveGameObjects(movePacket, host, 1)

	mod := model.GetPositionMod()

	if len(mod) != expectedLen {
		t.Error("Non expected len")
		return
	}

	if len(mod) == 0 && expectedLen == 0 {
		return
	}

	pos := mod[0].GetPosition()
	rot := mod[0].GetRotation()

	if mod[0].GetObjectId() != 1 || pos.GetX() != 1 || pos.GetY() != 1 || pos.GetZ() != 1 ||
		rot.GetX() != 1 || rot.GetY() != 1 || rot.GetZ() != 1 {
		t.Error("Ivalid pos")
	}

	model.ResetTempBuffers()

	move = make([]gameentities.Tranform, 0)
	move = append(move, gameentities.NewTransform(gameentities.NewGameObject(1, 1, 0, 3, gameentities.NewVector(1, 1, 1), gameentities.NewVector(1, 1, 1))))

	movePacket = datatransferobjects.NewGameUnreliableTickPacket(0, move, 1)
	model.MoveGameObjects(movePacket, 0, 1)

	mod = model.GetPositionMod()

	if len(mod) != 0 {
		t.Error("Invalid reset and distance check")
	}

	model.ResetTempBuffers()

	move = make([]gameentities.Tranform, 0)
	move = append(move, gameentities.NewTransform(gameentities.NewGameObject(1, 1, 0, 3, gameentities.NewVector(1, 2, 1), gameentities.NewVector(1, 2, 1))))

	movePacket = datatransferobjects.NewGameUnreliableTickPacket(0, move, 1)
	model.MoveGameObjects(movePacket, 0, 1)

	mod = model.GetPositionMod()

	if len(mod) != 1 {
		t.Error("Invalid reset and distance check")
	}
}

func TestGoReset(t *testing.T) {
	model := roommodels.NewGameObjectsModel(50, 30, false, ConstructWorkingAccessorWithMockData())
	model.AddGameObject(gameentities.NewGameObject(0, 1, 0, 0, gameentities.NewVector(0, 0, 0), gameentities.NewVector(0, 0, 0)), 1, 0, 0)
	model.ResetTempBuffers()

	mod1, mod2, mod3 := model.GetModification()

	if len(mod1) != 0 || len(mod2) != 0 || len(mod3) != 0 {
		t.Error("Ineffient reset")
	}
}

func TestGoRegister(t *testing.T) {
	model := roommodels.NewGameObjectsModel(50, 30, false, ConstructWorkingAccessorWithMockData())
	model.AddGameObject(gameentities.NewGameObject(0, 1, 0, 0, gameentities.NewVector(0, 0, 0), gameentities.NewVector(0, 0, 0)), 1, 0, 0)
	model.ResetTempBuffers()

	objs := model.GetGameObjects()

	if len(objs) != 1 || objs[0].GetCreationId() != 0 || objs[0].GetId() != 1 || objs[0].GetOwnerId() != 1 {
		t.Error("Obj not resigtred or data corrupted")
	}
}

func TestStaticsRetransmit(t *testing.T) {
	model := roommodels.NewGameObjectsModel(2, 5, false, ConstructWorkingAccessorWithMockData())

	for range 2 {
		model.AddGameObject(gameentities.NewGameObject(0, 1, 0, 0, gameentities.NewVector(0, 0, 0), gameentities.NewVector(0, 0, 0)), 1, 0, 0)
	}

	for i := range 30 { // emulate 1 second
		model.EvaluateStaticScore()
		model.StickStaticsToMoveDelta()

		mod := model.GetPositionMod()
		expectedScore := i + 1

		if len(mod) != 2 && expectedScore%5 == 0 && expectedScore != 0 {
			t.Errorf("Static glue is broken %v tick %v", len(mod), expectedScore)
		}

		model.ResetTempBuffers()
	}
}

func TestRetransmissionDisable(t *testing.T) {
	model := roommodels.NewGameObjectsModel(2, 5, true, ConstructWorkingAccessorWithMockData())

	for range 2 {
		model.AddGameObject(gameentities.NewGameObject(0, 1, 0, 0, gameentities.NewVector(0, 0, 0), gameentities.NewVector(0, 0, 0)), 1, 0, 0)
	}

	for range 30 { // emulate 1 second
		model.EvaluateStaticScore()
		model.StickStaticsToMoveDelta()

		mod := model.GetPositionMod()

		if len(mod) != 0 {
			t.Error("Disability was ignored")
		}

		model.ResetTempBuffers()
	}
}

func TestGenerationEvaluations(t *testing.T) {
	model := roommodels.NewGameObjectsModel(10, 10, true, ConstructWorkingAccessorWithMockData())
	model.AddGameObject(gameentities.NewGameObject(0, 1, 0, 2, gameentities.Vector3{}, gameentities.Vector3{}), 1, 0, 0)

	model.ResetTempBuffers()

	gen, has := model.ThreadUnsafeGetObjectGeneration(1)

	if !has {
		t.Error("onject evaporated?")
	}

	if gen != 0 {
		t.Error("gen must be 0 here")
	}

	wasRemoved := model.TryRemoveGameObject(1, 0, 0, 1)

	if !wasRemoved {
		t.Error("remove fail")
	}

	model.ResetTempBuffers()
	model.AddGameObject(gameentities.NewGameObject(0, 2, 0, 2, gameentities.Vector3{}, gameentities.Vector3{}), 1, 0, 10)
	model.ResetTempBuffers()

	gen, has = model.ThreadUnsafeGetObjectGeneration(1)

	if !has {
		t.Error("onject evaporated?")
	}

	if gen != 10 {
		t.Error("gen must be 0 here")
	}

	wasRemoved = model.TryRemoveGameObject(1, 0, 0, 15)

	if !wasRemoved {
		t.Error("remove fail")
	}
}

func TestABAMoveProblem(t *testing.T) {
	model := roommodels.NewGameObjectsModel(10, 10, true, ConstructWorkingAccessorWithMockData())
	model.AddGameObject(gameentities.NewGameObject(0, 1, 0, 2, gameentities.Vector3{}, gameentities.Vector3{}), 1, 0, 0)

	model.ResetTempBuffers()

	rmResult := model.TryRemoveGameObject(1, 1, 0, 1)

	if !rmResult {
		t.Error("remove fail")
	}

	model.ResetTempBuffers()

	model.AddGameObject(gameentities.NewGameObject(0, 2, 0, 4, gameentities.Vector3{}, gameentities.Vector3{}), 2, 0, 10)

	packet := datatransferobjects.NewGameUnreliableTickPacket(5, []gameentities.Tranform{
		gameentities.NewTransform(gameentities.NewGameObject(1, 2, 0, 4, gameentities.NewVector(10, 10, 10), gameentities.Vector3{})),
	}, 2)

	model.MoveGameObjects(packet, 0, packet.GetTick())

	posMod := model.GetPositionMod()

	if len(posMod) != 0 {
		t.Errorf("position mod fail %d", len(posMod))
	}
}

func TestABATransferProblem(t *testing.T) {
	model := roommodels.NewGameObjectsModel(10, 10, true, ConstructWorkingAccessorWithMockData())
	model.AddGameObject(gameentities.NewGameObject(0, 1, 0, 2, gameentities.Vector3{}, gameentities.Vector3{}), 1, 0, 0)

	model.ResetTempBuffers()

	rmResult := model.TryRemoveGameObject(1, 1, 0, 1)

	if !rmResult {
		t.Error("remove fail")
	}

	model.ResetTempBuffers()
	model.AddGameObject(gameentities.NewGameObject(0, 2, 0, 4, gameentities.Vector3{}, gameentities.Vector3{}), 2, 0, 11)
	model.ResetTempBuffers()

	model.TransferObjectsOwnershipToTargetClient([]uint32{1}, 5, 0, 6)

	_, _, transfer := model.GetModification()

	if len(transfer) != 0 {
		t.Error("generational protection violation")
	}

	model.ResetTempBuffers()

	model.TransferObjectsOwnershipToTargetClient([]uint32{1}, 15, 0, 30)

	_, _, transfer = model.GetModification()

	if len(transfer) != 2 || transfer[0] != 15 || transfer[1] != 1 {
		t.Error("valid transfer suddenly failed")
	}
}

func TestAutomiaticPostExitDeletion(t *testing.T) {
	model := roommodels.NewGameObjectsModel(10, 10, true, ConstructWorkingAccessorWithMockData())
	model.AddGameObject(gameentities.NewGameObject(0, 1, 1, 2, gameentities.Vector3{}, gameentities.Vector3{}), 1, 0, 0)

	model.ResetTempBuffers()

	removed := model.ProcessObjectsOwnedByDisconnectedPeer(1, 0, 1)

	if len(removed) != 1 {
		t.Error("non removed but must")
	}

	add, rm, tr := model.GetModification()

	if len(add) != 0 || len(rm) != 1 || len(tr) != 0 {
		t.Errorf("%v %v %v", len(add), len(rm), len(tr))
	}
}
