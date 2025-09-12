package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type FunctionListCmdStringMethod struct {
	source *v9src.FunctionListCmd
}

func (h *FunctionListCmdStringMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.String()
	return data.NewAnyValue(ret0), nil
}

func (h *FunctionListCmdStringMethod) GetName() string               { return "string" }
func (h *FunctionListCmdStringMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *FunctionListCmdStringMethod) GetIsStatic() bool             { return true }
func (h *FunctionListCmdStringMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *FunctionListCmdStringMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *FunctionListCmdStringMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
