package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type FTSearchCmdRawValMethod struct {
	source *v9src.FTSearchCmd
}

func (h *FTSearchCmdRawValMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.RawVal()
	return data.NewAnyValue(ret0), nil
}

func (h *FTSearchCmdRawValMethod) GetName() string               { return "rawVal" }
func (h *FTSearchCmdRawValMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *FTSearchCmdRawValMethod) GetIsStatic() bool             { return true }
func (h *FTSearchCmdRawValMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *FTSearchCmdRawValMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *FTSearchCmdRawValMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
