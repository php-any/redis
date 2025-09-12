package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type FTInfoCmdRawValMethod struct {
	source *v9src.FTInfoCmd
}

func (h *FTInfoCmdRawValMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.RawVal()
	return data.NewAnyValue(ret0), nil
}

func (h *FTInfoCmdRawValMethod) GetName() string               { return "rawVal" }
func (h *FTInfoCmdRawValMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *FTInfoCmdRawValMethod) GetIsStatic() bool             { return true }
func (h *FTInfoCmdRawValMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *FTInfoCmdRawValMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *FTInfoCmdRawValMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
