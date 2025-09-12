package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type JSONCmdArgsMethod struct {
	source *v9src.JSONCmd
}

func (h *JSONCmdArgsMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Args()
	return data.NewAnyValue(ret0), nil
}

func (h *JSONCmdArgsMethod) GetName() string               { return "args" }
func (h *JSONCmdArgsMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *JSONCmdArgsMethod) GetIsStatic() bool             { return true }
func (h *JSONCmdArgsMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *JSONCmdArgsMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *JSONCmdArgsMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
