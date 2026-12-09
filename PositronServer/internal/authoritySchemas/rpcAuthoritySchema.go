package authorityschemas

type RpcAuthoritySchema struct {
	IsUsed    bool `json:"_isUsed"`
	RpcTarget byte `json:"_rpcTarget"`
	RpcSource byte `json:"_rpcSource"`
}
