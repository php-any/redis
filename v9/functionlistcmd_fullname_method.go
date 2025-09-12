package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type FunctionListCmdFullNameMethod struct {
	source *v9src.FunctionListCmd
}

func (h *FunctionListCmdFullNameMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.FullName()
	return data.NewAnyValue(ret0), nil
}

func (h *FunctionListCmdFullNameMethod) GetName() string               { return "fullName" }
func (h *FunctionListCmdFullNameMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *FunctionListCmdFullNameMethod) GetIsStatic() bool             { return true }
func (h *FunctionListCmdFullNameMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *FunctionListCmdFullNameMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *FunctionListCmdFullNameMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
