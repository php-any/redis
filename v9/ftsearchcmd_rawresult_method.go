package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type FTSearchCmdRawResultMethod struct {
	source *v9src.FTSearchCmd
}

func (h *FTSearchCmdRawResultMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0, ret1 := h.source.RawResult()
	return data.NewArrayValue([]data.Value{data.NewAnyValue(ret0), data.NewAnyValue(ret1)}), nil
}

func (h *FTSearchCmdRawResultMethod) GetName() string               { return "rawResult" }
func (h *FTSearchCmdRawResultMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *FTSearchCmdRawResultMethod) GetIsStatic() bool             { return true }
func (h *FTSearchCmdRawResultMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *FTSearchCmdRawResultMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *FTSearchCmdRawResultMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
