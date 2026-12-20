using UnityEngine;
using Positron.Client.NetworkPrefabsAuthorities;
using System;

namespace Positron.Editor.AuthoritySchemaExporter.Data
{
    [Serializable]
    public struct PrefabAuthoritySchema
    {
        [SerializeField] private PrefabSpawnAuthority _spawnAuthority;
        [SerializeField] private PrefabDestroyAuthority _destroyAuthority;
        [SerializeField] private PrefabOwnershipAuthority _ownershipAuthority;
        [SerializeField] private PrefabMoveAuthority _prefabMoveAuthority;
        [SerializeField] private bool _doDestroyAfterOwnerQuit;

        public PrefabAuthoritySchema(PrefabSpawnAuthority sa, PrefabDestroyAuthority da, PrefabOwnershipAuthority oa, PrefabMoveAuthority ma, bool doDestroyAfterOwnerQuit)
        {
            _spawnAuthority = sa;
            _destroyAuthority = da;
            _ownershipAuthority = oa;
            _prefabMoveAuthority = ma;
            _doDestroyAfterOwnerQuit = doDestroyAfterOwnerQuit;
        }
    }
}