using Positron.Client.NetValues;

namespace Positron.Client.Room.Models.Interfaces
{
    public interface INetValuesNotifiable
    {
        void NotifyNetValueChanged(INetValueManaged managedValue, uint flatArrayIdDescriptor);
    }
}