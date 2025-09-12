package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type MapStringStringCmdArgsMethod struct {
	source *v9src.MapStringStringCmd
}

func (h *MapStringStringCmdArgsMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Args()
	return data.NewAnyValue(ret0), nil
}

func (h *MapStringStringCmdArgsMethod) GetName() string               { return "args" }
func (h *MapStringStringCmdArgsMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *MapStringStringCmdArgsMethod) GetIsStatic() bool             { return true }
func (h *MapStringStringCmdArgsMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *MapStringStringCmdArgsMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *MapStringStringCmdArgsMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
