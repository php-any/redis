package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type FTSynDumpCmdRawValMethod struct {
	source *v9src.FTSynDumpCmd
}

func (h *FTSynDumpCmdRawValMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.RawVal()
	return data.NewAnyValue(ret0), nil
}

func (h *FTSynDumpCmdRawValMethod) GetName() string               { return "rawVal" }
func (h *FTSynDumpCmdRawValMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *FTSynDumpCmdRawValMethod) GetIsStatic() bool             { return true }
func (h *FTSynDumpCmdRawValMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *FTSynDumpCmdRawValMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *FTSynDumpCmdRawValMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
