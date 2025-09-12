package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type JSONCmdStringMethod struct {
	source *v9src.JSONCmd
}

func (h *JSONCmdStringMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.String()
	return data.NewAnyValue(ret0), nil
}

func (h *JSONCmdStringMethod) GetName() string               { return "string" }
func (h *JSONCmdStringMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *JSONCmdStringMethod) GetIsStatic() bool             { return true }
func (h *JSONCmdStringMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *JSONCmdStringMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *JSONCmdStringMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
