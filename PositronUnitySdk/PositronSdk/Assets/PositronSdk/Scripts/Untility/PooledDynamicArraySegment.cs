using System;
using System.Buffers;
using System.Runtime.CompilerServices;

namespace Positron.Utility
{
    public sealed class PooledDynamicArraySegment<T> : IDisposable
    {
        private readonly bool _shallClearBuffer;

        private T[] _array;
        private int _count;

        public int Count => _count;
        public bool Disposed { get; private set; }

        public T this[int index]
        {
            get 
            {
                CheckOrThrowForIndexer(index);
                return _array[index];
            }

            set 
            {
                CheckOrThrowForIndexer(index);
                _array[index] = value;
            }
        }

        public PooledDynamicArraySegment(int capacity = 64)
        {
            _array = ArrayPool<T>.Shared.Rent(capacity);
            _shallClearBuffer = RuntimeHelpers.IsReferenceOrContainsReferences<T>();
        }

        public void Dispose()
        {
            if (Disposed)
            {
                return;
            }

            ArrayPool<T>.Shared.Return(_array, clearArray: _shallClearBuffer);
            Disposed = true;
        }

        public void Add(T item)
        {
            CheckOrThrowForDispose();
            CheckAndResize();

            _array[_count] = item;
            _count++;
        }

        public void RemoveAndDisorder(int indexAt)
        {
            CheckOrThrowForDispose();
            CheckOrThrowForIndexer(indexAt);

            _count--;
            _array[indexAt] = _array[_count];
            _array[_count] = default;
        }

        public void Clear()
        {
            CheckOrThrowForDispose();

            _array.AsSpan(0, _count).Clear();
            _count = 0;
        }

        public ArraySegment<T> ToArray() 
        {
            CheckOrThrowForDispose();

            return new ArraySegment<T>(_array, 0, _count);
        }

        private void CheckAndResize()
        {
            if (_count + 1 >= _array.Length)
            {
                T[] biggerArray = ArrayPool<T>.Shared.Rent(_count + 64);
                Array.Copy(_array, biggerArray, _count);
                ArrayPool<T>.Shared.Return(_array, clearArray: _shallClearBuffer);
                _array = biggerArray;
            }
        }

        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        private void CheckOrThrowForDispose()
        {
            if (Disposed)
            {
                throw new ObjectDisposedException(GetType().Name);
            }
        }

        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        private void CheckOrThrowForIndexer(int index)
        {
            CheckOrThrowForDispose();

            if (index >= _count || index < 0)
            {
                throw new IndexOutOfRangeException(nameof(index));
            }
        }
    }
}