package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type LCSCmdArgsMethod struct {
	source *v9src.LCSCmd
}

func (h *LCSCmdArgsMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Args()
	return data.NewAnyValue(ret0), nil
}

func (h *LCSCmdArgsMethod) GetName() string               { return "args" }
func (h *LCSCmdArgsMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *LCSCmdArgsMethod) GetIsStatic() bool             { return true }
func (h *LCSCmdArgsMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *LCSCmdArgsMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *LCSCmdArgsMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
