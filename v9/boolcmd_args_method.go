package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type BoolCmdArgsMethod struct {
	source *v9src.BoolCmd
}

func (h *BoolCmdArgsMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Args()
	return data.NewAnyValue(ret0), nil
}

func (h *BoolCmdArgsMethod) GetName() string               { return "args" }
func (h *BoolCmdArgsMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *BoolCmdArgsMethod) GetIsStatic() bool             { return true }
func (h *BoolCmdArgsMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *BoolCmdArgsMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *BoolCmdArgsMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
