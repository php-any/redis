package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type FunctionListCmdFirstMethod struct {
	source *v9src.FunctionListCmd
}

func (h *FunctionListCmdFirstMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0, ret1 := h.source.First()
	return data.NewArrayValue([]data.Value{data.NewAnyValue(ret0), data.NewAnyValue(ret1)}), nil
}

func (h *FunctionListCmdFirstMethod) GetName() string               { return "first" }
func (h *FunctionListCmdFirstMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *FunctionListCmdFirstMethod) GetIsStatic() bool             { return true }
func (h *FunctionListCmdFirstMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *FunctionListCmdFirstMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *FunctionListCmdFirstMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
