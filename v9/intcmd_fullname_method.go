package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type IntCmdFullNameMethod struct {
	source *v9src.IntCmd
}

func (h *IntCmdFullNameMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.FullName()
	return data.NewAnyValue(ret0), nil
}

func (h *IntCmdFullNameMethod) GetName() string               { return "fullName" }
func (h *IntCmdFullNameMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *IntCmdFullNameMethod) GetIsStatic() bool             { return true }
func (h *IntCmdFullNameMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *IntCmdFullNameMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *IntCmdFullNameMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
