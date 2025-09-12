package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type FunctionListCmdValMethod struct {
	source *v9src.FunctionListCmd
}

func (h *FunctionListCmdValMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Val()
	return data.NewAnyValue(ret0), nil
}

func (h *FunctionListCmdValMethod) GetName() string               { return "val" }
func (h *FunctionListCmdValMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *FunctionListCmdValMethod) GetIsStatic() bool             { return true }
func (h *FunctionListCmdValMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *FunctionListCmdValMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *FunctionListCmdValMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
