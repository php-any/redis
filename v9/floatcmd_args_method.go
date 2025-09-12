package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type FloatCmdArgsMethod struct {
	source *v9src.FloatCmd
}

func (h *FloatCmdArgsMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Args()
	return data.NewAnyValue(ret0), nil
}

func (h *FloatCmdArgsMethod) GetName() string               { return "args" }
func (h *FloatCmdArgsMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *FloatCmdArgsMethod) GetIsStatic() bool             { return true }
func (h *FloatCmdArgsMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *FloatCmdArgsMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *FloatCmdArgsMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
