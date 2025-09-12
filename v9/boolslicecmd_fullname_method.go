package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type BoolSliceCmdFullNameMethod struct {
	source *v9src.BoolSliceCmd
}

func (h *BoolSliceCmdFullNameMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.FullName()
	return data.NewAnyValue(ret0), nil
}

func (h *BoolSliceCmdFullNameMethod) GetName() string               { return "fullName" }
func (h *BoolSliceCmdFullNameMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *BoolSliceCmdFullNameMethod) GetIsStatic() bool             { return true }
func (h *BoolSliceCmdFullNameMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *BoolSliceCmdFullNameMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *BoolSliceCmdFullNameMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
