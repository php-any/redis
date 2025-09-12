package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type IntCmdResultMethod struct {
	source *v9src.IntCmd
}

func (h *IntCmdResultMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0, ret1 := h.source.Result()
	return data.NewArrayValue([]data.Value{data.NewAnyValue(ret0), data.NewAnyValue(ret1)}), nil
}

func (h *IntCmdResultMethod) GetName() string               { return "result" }
func (h *IntCmdResultMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *IntCmdResultMethod) GetIsStatic() bool             { return true }
func (h *IntCmdResultMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *IntCmdResultMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *IntCmdResultMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
