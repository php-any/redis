package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type FunctionListCmdResultMethod struct {
	source *v9src.FunctionListCmd
}

func (h *FunctionListCmdResultMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0, ret1 := h.source.Result()
	return data.NewArrayValue([]data.Value{data.NewAnyValue(ret0), data.NewAnyValue(ret1)}), nil
}

func (h *FunctionListCmdResultMethod) GetName() string               { return "result" }
func (h *FunctionListCmdResultMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *FunctionListCmdResultMethod) GetIsStatic() bool             { return true }
func (h *FunctionListCmdResultMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *FunctionListCmdResultMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *FunctionListCmdResultMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
