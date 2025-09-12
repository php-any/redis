package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type JSONCmdValMethod struct {
	source *v9src.JSONCmd
}

func (h *JSONCmdValMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Val()
	return data.NewAnyValue(ret0), nil
}

func (h *JSONCmdValMethod) GetName() string               { return "val" }
func (h *JSONCmdValMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *JSONCmdValMethod) GetIsStatic() bool             { return true }
func (h *JSONCmdValMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *JSONCmdValMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *JSONCmdValMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
