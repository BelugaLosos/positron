package tests

import (
	authorityschemas "positron/internal/authoritySchemas"
	"testing"
)

func TestParsingJson(t *testing.T) {
	mockJson := `{"_prefabsAuthoritySchemas":[{"_spawnAuthority": 2,"_destroyAuthority": 1,"_ownershipAuthority":2,"_prefabMoveAuthority":1,"_doDestroyAfterOwnerQuit":true}],"_netValuesAuthoritySchemas":[{"_netValuesOfObject":[{"_auhority":1}]}],"_rpcAuthoritySchema":[{"_isUsed": true,"_rpcTarget": 2,"_rpcSource": 1}]}`
	accesor := authorityschemas.NewAuthoritySchemasAccesor()

	if err := accesor.ParseJson([]byte(mockJson)); err != nil {
		t.Error(err)
	}

	if accesor.GetPrefabsCount() != 1 {
		t.Error("data corrupted")
	}

	if accesor.GetNetValuesCount() != 1 {
		t.Error("data corrupted")
	}

	if accesor.GetRpcsCount() != 1 {
		t.Errorf("data corrupted")
	}

	if scheme, success := accesor.GetPrefabAuthority(0); !success || scheme.SpawnAuthoruty != 2 || scheme.DestroyAuthority != 1 || scheme.OwnershipTransferAuthority != 2 || scheme.MoveAuthority != 1 || scheme.DoDestroyAfterOwnerQuit != true {
		t.Errorf("Object authority data corrupted %v", scheme)
	}

	if scheme, success, errCode := accesor.GetNetValueAuthority(0, 0); !success || scheme.NetValueChangesAuthority != 1 {
		t.Errorf("Net value authority data corrupted %v %v", errCode, scheme)
	}

	if schema, success := accesor.GetRpcAuthority(0); !success || !schema.IsUsed || schema.RpcSource != 1 || schema.RpcTarget != 2 {
		t.Errorf("Rpc authority corrupted %v", schema)
	}
}

func TestConfigAccessViolationProof(t *testing.T) {
	mockJson := `{"_prefabsAuthoritySchemas":[{"_spawnAuthority": 2,"_destroyAuthority": 1,"_ownershipAuthority":2,"_prefabMoveAuthority":1,"_doDestroyAfterOwnerQuit":true}],"_netValuesAuthoritySchemas":[{"_netValuesOfObject":[{"_auhority":1}]}],"_rpcAuthoritySchema":[{"_isUsed": true,"_rpcTarget": 2,"_rpcSource": 1}]}`
	accesor := authorityschemas.NewAuthoritySchemasAccesor()

	if err := accesor.ParseJson([]byte(mockJson)); err != nil {
		t.Error(err)
	}

	if _, success := accesor.GetPrefabAuthority(0); !success {
		t.Error("Protection is not working")
	}

	if _, success := accesor.GetPrefabAuthority(0); !success {
		t.Error("Unexpected error wrihe reading valid object id")
	}

	if _, success, _ := accesor.GetNetValueAuthority(0, 0); !success {
		t.Error("Protection is not working")
	}

	if _, success, _ := accesor.GetNetValueAuthority(0, 0); !success {
		t.Error("Protection is not working")
	}

	if _, success, _ := accesor.GetNetValueAuthority(0, 0); !success {
		t.Error("Unexpected error while reading valid combination of prefId and valId")
	}
}
