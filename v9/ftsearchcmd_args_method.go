package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type FTSearchCmdArgsMethod struct {
	source *v9src.FTSearchCmd
}

func (h *FTSearchCmdArgsMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Args()
	return data.NewAnyValue(ret0), nil
}

func (h *FTSearchCmdArgsMethod) GetName() string               { return "args" }
func (h *FTSearchCmdArgsMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *FTSearchCmdArgsMethod) GetIsStatic() bool             { return true }
func (h *FTSearchCmdArgsMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *FTSearchCmdArgsMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *FTSearchCmdArgsMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
