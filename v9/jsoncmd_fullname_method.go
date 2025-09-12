package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type JSONCmdFullNameMethod struct {
	source *v9src.JSONCmd
}

func (h *JSONCmdFullNameMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.FullName()
	return data.NewAnyValue(ret0), nil
}

func (h *JSONCmdFullNameMethod) GetName() string               { return "fullName" }
func (h *JSONCmdFullNameMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *JSONCmdFullNameMethod) GetIsStatic() bool             { return true }
func (h *JSONCmdFullNameMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *JSONCmdFullNameMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *JSONCmdFullNameMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
