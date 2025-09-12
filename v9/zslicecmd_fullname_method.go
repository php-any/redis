package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type ZSliceCmdFullNameMethod struct {
	source *v9src.ZSliceCmd
}

func (h *ZSliceCmdFullNameMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.FullName()
	return data.NewAnyValue(ret0), nil
}

func (h *ZSliceCmdFullNameMethod) GetName() string               { return "fullName" }
func (h *ZSliceCmdFullNameMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *ZSliceCmdFullNameMethod) GetIsStatic() bool             { return true }
func (h *ZSliceCmdFullNameMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *ZSliceCmdFullNameMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *ZSliceCmdFullNameMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
