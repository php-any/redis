package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type JSONCmdNameMethod struct {
	source *v9src.JSONCmd
}

func (h *JSONCmdNameMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Name()
	return data.NewAnyValue(ret0), nil
}

func (h *JSONCmdNameMethod) GetName() string               { return "name" }
func (h *JSONCmdNameMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *JSONCmdNameMethod) GetIsStatic() bool             { return true }
func (h *JSONCmdNameMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *JSONCmdNameMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *JSONCmdNameMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
