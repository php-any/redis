package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type FTSpellCheckCmdRawValMethod struct {
	source *v9src.FTSpellCheckCmd
}

func (h *FTSpellCheckCmdRawValMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.RawVal()
	return data.NewAnyValue(ret0), nil
}

func (h *FTSpellCheckCmdRawValMethod) GetName() string               { return "rawVal" }
func (h *FTSpellCheckCmdRawValMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *FTSpellCheckCmdRawValMethod) GetIsStatic() bool             { return true }
func (h *FTSpellCheckCmdRawValMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *FTSpellCheckCmdRawValMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *FTSpellCheckCmdRawValMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
