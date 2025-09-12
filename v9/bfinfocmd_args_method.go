package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type BFInfoCmdArgsMethod struct {
	source *v9src.BFInfoCmd
}

func (h *BFInfoCmdArgsMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Args()
	return data.NewAnyValue(ret0), nil
}

func (h *BFInfoCmdArgsMethod) GetName() string               { return "args" }
func (h *BFInfoCmdArgsMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *BFInfoCmdArgsMethod) GetIsStatic() bool             { return true }
func (h *BFInfoCmdArgsMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *BFInfoCmdArgsMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *BFInfoCmdArgsMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
