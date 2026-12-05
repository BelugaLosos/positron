using Positron.Client.Interfaces;
using Positron.Client.Mono;
using Positron.Client.Room.Models.Interfaces;
using System;

namespace Positron.Client.NetValues
{
    public interface INetValueManaged
    {
        bool IsFullyInited { get; } 
        NetValueAuthority Authority { get; }
        event Action changed;
        void MarkInited(uint flatArrayIdDescriptor, INetValuesNotifiable model);
        void BindNetworkObject(PositronNetworkIdentity identity, bool predictable, NetValueAuthority authority);
        int SerializeSelfTo(Span<byte> container, IPositronSerializer serializer);
        void DeserializeSelfFrom(ReadOnlyMemory<byte> container, IPositronSerializer serializer);
    }
}