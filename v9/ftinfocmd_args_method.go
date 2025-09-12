package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type FTInfoCmdArgsMethod struct {
	source *v9src.FTInfoCmd
}

func (h *FTInfoCmdArgsMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Args()
	return data.NewAnyValue(ret0), nil
}

func (h *FTInfoCmdArgsMethod) GetName() string               { return "args" }
func (h *FTInfoCmdArgsMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *FTInfoCmdArgsMethod) GetIsStatic() bool             { return true }
func (h *FTInfoCmdArgsMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *FTInfoCmdArgsMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *FTInfoCmdArgsMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
