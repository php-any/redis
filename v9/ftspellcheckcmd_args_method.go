package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type FTSpellCheckCmdArgsMethod struct {
	source *v9src.FTSpellCheckCmd
}

func (h *FTSpellCheckCmdArgsMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Args()
	return data.NewAnyValue(ret0), nil
}

func (h *FTSpellCheckCmdArgsMethod) GetName() string               { return "args" }
func (h *FTSpellCheckCmdArgsMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *FTSpellCheckCmdArgsMethod) GetIsStatic() bool             { return true }
func (h *FTSpellCheckCmdArgsMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *FTSpellCheckCmdArgsMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *FTSpellCheckCmdArgsMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
