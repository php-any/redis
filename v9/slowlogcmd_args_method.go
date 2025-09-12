package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type SlowLogCmdArgsMethod struct {
	source *v9src.SlowLogCmd
}

func (h *SlowLogCmdArgsMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Args()
	return data.NewAnyValue(ret0), nil
}

func (h *SlowLogCmdArgsMethod) GetName() string               { return "args" }
func (h *SlowLogCmdArgsMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *SlowLogCmdArgsMethod) GetIsStatic() bool             { return true }
func (h *SlowLogCmdArgsMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *SlowLogCmdArgsMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *SlowLogCmdArgsMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
