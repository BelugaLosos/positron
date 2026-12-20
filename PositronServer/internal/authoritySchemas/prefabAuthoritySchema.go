package authorityschemas

type PrefabAuthoritySchema struct {
	SpawnAuthoruty             byte `json:"_spawnAuthority"`
	DestroyAuthority           byte `json:"_destroyAuthority"`
	OwnershipTransferAuthority byte `json:"_ownershipAuthority"`
	MoveAuthority              byte `json:"_prefabMoveAuthority"`
	DoDestroyAfterOwnerQuit    bool `json:"_doDestroyAfterOwnerQuit"`
}
