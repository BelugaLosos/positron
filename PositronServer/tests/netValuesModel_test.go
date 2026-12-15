package tests

import (
	"encoding/binary"
	gameentities "positron/game/gameEntities"
	roommodels "positron/game/room/roomModels"
	"testing"
)

func TestAddValue(t *testing.T) {
	gameObjectsModel := roommodels.NewGameObjectsModel(1, 2, true, ConstructWorkingAccessorWithMockData())
	gameObjectsModel.AddGameObject(gameentities.NewGameObject(0, 3, 0, 1, gameentities.Vector3{}, gameentities.Vector3{}), 3, 0, 0)
	model := roommodels.NewNetValuesModel(gameObjectsModel, ConstructWorkingAccessorWithMockData())
	arenaImitation := make([]byte, 0, 4)
	arenaImitation = binary.BigEndian.AppendUint32(arenaImitation, 1245)

	model.PutTransientDataIncoming(arenaImitation)
	model.AddValue(gameentities.NewNetValueAsTransient(0, 4, 1, 2, false), 3, 0)

	modMeta := model.GetAdden()
	modArena := model.ReadLocalTransientArena()

	if len(modMeta) != 1 {
		t.Error("No any mod while expected")
	} else if modMeta[0].GetIsDeleting() == true || modMeta[0].GetValueId() != 2 || modMeta[0].GetParentObjectId() != 1 {
		t.Errorf("Mod content error %v", modMeta[0])
	} else if len(modArena) != 4 {
		t.Errorf("invalid arena len %v", len(modArena))
	} else if binary.BigEndian.Uint32(modArena) != 1245 {
		t.Errorf("arena data corrupted %v", binary.BigEndian.Uint32(modArena))
	}
}

func TestReset(t *testing.T) {
	gameObjectsModel := roommodels.NewGameObjectsModel(1, 2, true, ConstructWorkingAccessorWithMockData())
	gameObjectsModel.AddGameObject(gameentities.NewGameObject(0, 3, 0, 1, gameentities.Vector3{}, gameentities.Vector3{}), 3, 0, 0)
	model := roommodels.NewNetValuesModel(gameObjectsModel, ConstructWorkingAccessorWithMockData())
	arenaImitation := make([]byte, 0, 4)
	arenaImitation = binary.BigEndian.AppendUint32(arenaImitation, 1245)

	model.PutTransientDataIncoming(arenaImitation)
	model.AddValue(gameentities.NewNetValueAsTransient(0, 4, 1, 0, false), 3, 0)
	model.ModifyValue(gameentities.NewPersistentNetValue(1, 0, 4, false), 3, 0)

	am := model.GetAdden()

	if len(am) != 1 {
		t.Error("fictive add")
	}

	model.ResetTempBuffers()

	addMeta := model.GetAdden()
	modMeta := model.GetModified()
	modArena := model.ReadLocalTransientArena()

	if len(modMeta) != 0 || len(addMeta) != 0 {
		t.Error("Iefficient reset")
	} else if len(modArena) != 0 {
		t.Error("Arena not resetted")
	}
}

func TestValueMod(t *testing.T) {
	gameObjectsModel := roommodels.NewGameObjectsModel(1, 2, true, ConstructWorkingAccessorWithMockData())
	gameObjectsModel.AddGameObject(gameentities.NewGameObject(0, 3, 0, 1, gameentities.Vector3{}, gameentities.Vector3{}), 3, 0, 0)
	model := roommodels.NewNetValuesModel(gameObjectsModel, ConstructWorkingAccessorWithMockData())
	arenaImitation := make([]byte, 4)
	model.PutTransientDataIncoming(arenaImitation)
	model.AddValue(gameentities.NewNetValueAsTransient(0, 4, 1, 0, false), 3, 0)

	model.ResetTempBuffers()

	binary.BigEndian.PutUint32(arenaImitation, 67)
	model.PutTransientDataIncoming(arenaImitation)
	modVal := gameentities.NewPersistentNetValue(1, 0, 4, false)

	model.ModifyValue(modVal, 3, 0)

	modMeta := model.GetModified()
	modArena := model.ReadLocalTransientArena()

	if len(modMeta) != 1 {
		t.Errorf("No any mod while expected %v != 1", len(modMeta))
	} else if modMeta[0].GetIsDeleting() == true || modMeta[0].GetArrayDescriptor() != 1 {
		t.Errorf("Mod content error %v", modMeta[0])
	} else if len(modArena) != 4 {
		t.Errorf("invalid arena len %v", len(modArena))
	} else if binary.BigEndian.Uint32(modArena) != 67 {
		t.Errorf("arena data corrupted %v", binary.BigEndian.Uint32(modArena))
	}

	model.ResetTempBuffers()

	modMeta = model.GetModified()
	modArena = model.ReadLocalTransientArena()

	if len(modMeta) != 0 {
		t.Error("Iefficient reset")
	} else if len(modArena) != 0 {
		t.Error("Arena not resetted")
	}
}

func TestValueDeletion(t *testing.T) {
	gameObjectsModel := roommodels.NewGameObjectsModel(1, 2, true, ConstructWorkingAccessorWithMockData())
	gameObjectsModel.AddGameObject(gameentities.NewGameObject(0, 3, 0, 1, gameentities.Vector3{}, gameentities.Vector3{}), 3, 0, 0)
	gameObjectsModel.AddGameObject(gameentities.NewGameObject(0, 3, 0, 1, gameentities.Vector3{}, gameentities.Vector3{}), 3, 0, 0)
	model := roommodels.NewNetValuesModel(gameObjectsModel, ConstructWorkingAccessorWithMockData())
	arenaImitation := make([]byte, 4)
	model.PutTransientDataIncoming(arenaImitation)

	for range uint16(10) {
		model.AddValue(gameentities.NewNetValueAsTransient(0, 4, 1, 0, false), 3, 0)
	}

	for range uint16(10) {
		model.AddValue(gameentities.NewNetValueAsTransient(0, 4, 2, 0, false), 3, 0)
	}

	model.ResetTempBuffers()

	model.RemoveAllValuesFromObject(1)

	modMeta := model.GetModified()
	modArena := model.ReadLocalTransientArena()

	if len(modMeta) != 10 {
		t.Errorf("Deletion mod is not collected %v", len(modMeta))
	} else if modMeta[0].GetIsDeleting() == false {
		t.Error("Delete is not efficient")
	} else if len(modArena) != 0 {
		t.Errorf("Unexpected arena %v", modArena)
	}
}

func TestGetValues(t *testing.T) {
	gameObjectsModel := roommodels.NewGameObjectsModel(1, 2, true, ConstructWorkingAccessorWithMockData())
	gameObjectsModel.AddGameObject(gameentities.NewGameObject(0, 3, 0, 1, gameentities.Vector3{}, gameentities.Vector3{}), 3, 0, 0)
	model := roommodels.NewNetValuesModel(gameObjectsModel, ConstructWorkingAccessorWithMockData())
	arenaImitation := make([]byte, 0, 4)
	arenaImitation = binary.BigEndian.AppendUint32(arenaImitation, 1245)

	model.PutTransientDataIncoming(arenaImitation)
	model.AddValue(gameentities.NewNetValueAsTransient(0, 4, 1, 0, false), 3, 0)

	model.ResetTempBuffers()

	meta, arena := model.GetValues()
	dptr, dlen := meta[0].GetTransientMemoryDescriptor()

	if len(meta) != 1 || binary.BigEndian.Uint32(arena[dptr:dlen]) != 1245 {
		t.Error("data corruption")
	}
}

func TestAuthorityViolationOnModify(t *testing.T) {
	gameObjectsModel := roommodels.NewGameObjectsModel(1, 2, true, ConstructWorkingAccessorWithMockData())
	gameObjectsModel.AddGameObject(gameentities.NewGameObject(0, 3, 0, 1, gameentities.Vector3{}, gameentities.Vector3{}), 3, 0, 0)
	model := roommodels.NewNetValuesModel(gameObjectsModel, ConstructWorkingAccessorWithMockData())
	arenaImitation := make([]byte, 0, 4)
	arenaImitation = binary.BigEndian.AppendUint32(arenaImitation, 1245)

	model.PutTransientDataIncoming(arenaImitation)
	model.AddValue(gameentities.NewNetValueAsTransient(0, 4, 1, 2, false), 3, 0)

	model.ModifyValue(gameentities.NewPersistentNetValue(1, 0, 4, false), 1, 0)

	if len(model.GetModified()) != 0 {
		t.Error("Modification without acces of control object detected")
	}
}

func TestCreatingZombieValues(t *testing.T) {
	gameObjectsModel := roommodels.NewGameObjectsModel(1, 2, true, ConstructWorkingAccessorWithMockData())
	model := roommodels.NewNetValuesModel(gameObjectsModel, ConstructWorkingAccessorWithMockData())
	arenaImitation := make([]byte, 0, 4)
	arenaImitation = binary.BigEndian.AppendUint32(arenaImitation, 1245)

	model.PutTransientDataIncoming(arenaImitation)
	model.AddValue(gameentities.NewNetValueAsTransient(0, 4, 1, 0, false), 3, 0)

	if len(model.GetAdden()) != 0 {
		t.Error("Creation value on non-existing or pooled entity id (game object) detected")
	}
}

func TestCreatingOnForeignObject(t *testing.T) {
	gameObjectsModel := roommodels.NewGameObjectsModel(1, 2, true, ConstructWorkingAccessorWithMockData())
	gameObjectsModel.AddGameObject(gameentities.NewGameObject(0, 3, 0, 1, gameentities.Vector3{}, gameentities.Vector3{}), 3, 0, 0)
	model := roommodels.NewNetValuesModel(gameObjectsModel, ConstructWorkingAccessorWithMockData())
	arenaImitation := make([]byte, 0, 4)
	arenaImitation = binary.BigEndian.AppendUint32(arenaImitation, 1245)

	model.PutTransientDataIncoming(arenaImitation)
	model.AddValue(gameentities.NewNetValueAsTransient(0, 4, 1, 2, false), 1, 0)

	if len(model.GetAdden()) != 0 {
		t.Error("Adding without acces of control object detected")
	}
}

func TestAddingEmptyValue(t *testing.T) {
	gameObjectsModel := roommodels.NewGameObjectsModel(1, 2, true, ConstructWorkingAccessorWithMockData())
	gameObjectsModel.AddGameObject(gameentities.NewGameObject(0, 3, 0, 1, gameentities.Vector3{}, gameentities.Vector3{}), 3, 0, 0)
	model := roommodels.NewNetValuesModel(gameObjectsModel, ConstructWorkingAccessorWithMockData())
	arenaImitation := make([]byte, 0, 4)
	arenaImitation = binary.BigEndian.AppendUint32(arenaImitation, 1245)

	model.PutTransientDataIncoming(arenaImitation)
	model.AddValue(gameentities.NewNetValueAsTransient(0, 0, 1, 2, false), 3, 0)

	if len(model.GetAdden()) != 0 {
		t.Error("Adding empty value")
	}
}

func TestModEmptyValue(t *testing.T) {
	gameObjectsModel := roommodels.NewGameObjectsModel(1, 2, true, ConstructWorkingAccessorWithMockData())
	gameObjectsModel.AddGameObject(gameentities.NewGameObject(0, 3, 0, 1, gameentities.Vector3{}, gameentities.Vector3{}), 3, 0, 0)
	model := roommodels.NewNetValuesModel(gameObjectsModel, ConstructWorkingAccessorWithMockData())
	arenaImitation := make([]byte, 0, 4)
	arenaImitation = binary.BigEndian.AppendUint32(arenaImitation, 1245)

	model.PutTransientDataIncoming(arenaImitation)
	model.AddValue(gameentities.NewNetValueAsTransient(0, 4, 1, 2, false), 3, 0)

	model.ResetTempBuffers()

	model.ModifyValue(gameentities.NewPersistentNetValue(1, 0, 0, false), 3, 0)

	if len(model.GetModified()) != 0 {
		t.Error("modifying as empty value empty value")
	}
}

func TestAddValueWithHostAuthority(t *testing.T) {
	gameObjectsModel := roommodels.NewGameObjectsModel(1, 2, true, ConstructWorkingAccessorWithMockData())
	gameObjectsModel.AddGameObject(gameentities.NewGameObject(0, 3, 0, 1, gameentities.Vector3{}, gameentities.Vector3{}), 3, 0, 0)
	model := roommodels.NewNetValuesModel(gameObjectsModel, ConstructWorkingAccessorWithMockData())
	arenaImitation := make([]byte, 0, 4)
	arenaImitation = binary.BigEndian.AppendUint32(arenaImitation, 1245)

	model.PutTransientDataIncoming(arenaImitation)
	model.AddValue(gameentities.NewNetValueAsTransient(0, 4, 1, 1, false), 1, 1)

	modMeta := model.GetAdden()
	modArena := model.ReadLocalTransientArena()

	if len(modMeta) != 1 {
		t.Error("No any mod while expected")
	} else if modMeta[0].GetIsDeleting() == true || modMeta[0].GetValueId() != 1 || modMeta[0].GetParentObjectId() != 1 {
		t.Errorf("Mod content error %v", modMeta[0])
	} else if len(modArena) != 4 {
		t.Errorf("invalid arena len %v", len(modArena))
	} else if binary.BigEndian.Uint32(modArena) != 1245 {
		t.Errorf("arena data corrupted %v", binary.BigEndian.Uint32(modArena))
	}
}

func TestValueModWithHostAuthority(t *testing.T) {
	gameObjectsModel := roommodels.NewGameObjectsModel(1, 2, true, ConstructWorkingAccessorWithMockData())
	gameObjectsModel.AddGameObject(gameentities.NewGameObject(0, 3, 0, 1, gameentities.Vector3{}, gameentities.Vector3{}), 3, 0, 0)
	model := roommodels.NewNetValuesModel(gameObjectsModel, ConstructWorkingAccessorWithMockData())
	arenaImitation := make([]byte, 4)
	model.PutTransientDataIncoming(arenaImitation)
	model.AddValue(gameentities.NewNetValueAsTransient(0, 4, 1, 1, false), 1, 1)

	model.ResetTempBuffers()

	binary.BigEndian.PutUint32(arenaImitation, 67)
	model.PutTransientDataIncoming(arenaImitation)
	modVal := gameentities.NewPersistentNetValue(1, 0, 4, false)

	model.ModifyValue(modVal, 1, 1)

	modMeta := model.GetModified()
	modArena := model.ReadLocalTransientArena()

	if len(modMeta) != 1 {
		t.Errorf("No any mod while expected %v != 1", len(modMeta))
	} else if modMeta[0].GetIsDeleting() == true || modMeta[0].GetArrayDescriptor() != 1 {
		t.Errorf("Mod content error %v", modMeta[0])
	} else if len(modArena) != 4 {
		t.Errorf("invalid arena len %v", len(modArena))
	} else if binary.BigEndian.Uint32(modArena) != 67 {
		t.Errorf("arena data corrupted %v", binary.BigEndian.Uint32(modArena))
	}

	model.ResetTempBuffers()

	modMeta = model.GetModified()
	modArena = model.ReadLocalTransientArena()

	if len(modMeta) != 0 {
		t.Error("Iefficient reset")
	} else if len(modArena) != 0 {
		t.Error("Arena not resetted")
	}
}
