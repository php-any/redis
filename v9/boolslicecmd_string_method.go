package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type BoolSliceCmdStringMethod struct {
	source *v9src.BoolSliceCmd
}

func (h *BoolSliceCmdStringMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.String()
	return data.NewAnyValue(ret0), nil
}

func (h *BoolSliceCmdStringMethod) GetName() string               { return "string" }
func (h *BoolSliceCmdStringMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *BoolSliceCmdStringMethod) GetIsStatic() bool             { return true }
func (h *BoolSliceCmdStringMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *BoolSliceCmdStringMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *BoolSliceCmdStringMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
