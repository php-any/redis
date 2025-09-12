package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type DurationCmdArgsMethod struct {
	source *v9src.DurationCmd
}

func (h *DurationCmdArgsMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Args()
	return data.NewAnyValue(ret0), nil
}

func (h *DurationCmdArgsMethod) GetName() string               { return "args" }
func (h *DurationCmdArgsMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *DurationCmdArgsMethod) GetIsStatic() bool             { return true }
func (h *DurationCmdArgsMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *DurationCmdArgsMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *DurationCmdArgsMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
