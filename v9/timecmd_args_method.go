package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type TimeCmdArgsMethod struct {
	source *v9src.TimeCmd
}

func (h *TimeCmdArgsMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Args()
	return data.NewAnyValue(ret0), nil
}

func (h *TimeCmdArgsMethod) GetName() string               { return "args" }
func (h *TimeCmdArgsMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *TimeCmdArgsMethod) GetIsStatic() bool             { return true }
func (h *TimeCmdArgsMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *TimeCmdArgsMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *TimeCmdArgsMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
