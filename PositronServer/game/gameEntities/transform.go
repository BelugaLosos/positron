package gameentities

import (
	"errors"

	"github.com/vmihailenco/msgpack/v5"
)

type Tranform struct {
	staticScoreCounter int // THIS FIELD MUST BE INGNORED IN SERIALIZATION/DESERIALIZATION OF DATA

	position Vector3
	rotation Vector3
	objectId uint32

	lastCreationOrRemoveTick uint32 // server only
}

func NewTransform(gameObject GameObject) Tranform {
	return Tranform{
		objectId:                 gameObject.GetId(),
		position:                 gameObject.GetPosition(),
		rotation:                 gameObject.GetRotation(),
		lastCreationOrRemoveTick: gameObject.GetLastCreationOrRemoveTick(),
	}
}

func (t *Tranform) EncodeMsgpack(enc *msgpack.Encoder) error {
	enc.UseCompactInts(true)
	enc.UseCompactFloats(true)
	arrErr := enc.EncodeArrayLen(3)
	err := enc.EncodeUint(uint64(t.objectId))

	if arrErr != nil {
		return arrErr
	}

	if err != nil {
		return err
	}

	err = t.position.EncodeMsgpack(enc)

	if err != nil {
		return err
	}

	err = t.rotation.EncodeMsgpack(enc)

	return err
}

func (t *Tranform) DecodeMsgpack(dec *msgpack.Decoder) error {
	arrLen, arrErr := dec.DecodeArrayLen()
	objectId, err := dec.DecodeUint32()

	if arrErr != nil {
		return arrErr
	}

	if arrLen != 3 {
		return errors.New("Transform arr invalid!")
	}

	if err != nil {
		return err
	}

	err = t.position.DecodeMsgpack(dec)

	if err != nil {
		return err
	}

	err = t.rotation.DecodeMsgpack(dec)

	t.objectId = objectId

	return err
}

func (t *Tranform) GetObjectId() uint32 {
	return t.objectId
}

func (t *Tranform) GetPosition() Vector3 {
	return t.position
}

func (t *Tranform) GetRotation() Vector3 {
	return t.rotation
}

func (t *Tranform) Move(pos, rot Vector3) {
	t.position = pos
	t.rotation = rot
}

func (t *Tranform) GetStaticScore() int {
	return t.staticScoreCounter
}

func (t *Tranform) EvaluateStaticScore() {
	t.staticScoreCounter++
}

func (t *Tranform) ResetStaticScore() {
	t.staticScoreCounter = 0
}

func (t *Tranform) UpdateLastTick(tick uint32) {
	if tick < t.lastCreationOrRemoveTick {
		return
	}

	t.lastCreationOrRemoveTick = tick
}

func (t *Tranform) GetLastCreationOrRemoveTick() uint32 {
	return t.lastCreationOrRemoveTick
}
