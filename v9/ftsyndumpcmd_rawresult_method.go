package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type FTSynDumpCmdRawResultMethod struct {
	source *v9src.FTSynDumpCmd
}

func (h *FTSynDumpCmdRawResultMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0, ret1 := h.source.RawResult()
	return data.NewArrayValue([]data.Value{data.NewAnyValue(ret0), data.NewAnyValue(ret1)}), nil
}

func (h *FTSynDumpCmdRawResultMethod) GetName() string               { return "rawResult" }
func (h *FTSynDumpCmdRawResultMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *FTSynDumpCmdRawResultMethod) GetIsStatic() bool             { return true }
func (h *FTSynDumpCmdRawResultMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *FTSynDumpCmdRawResultMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *FTSynDumpCmdRawResultMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
