package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type FTInfoCmdRawResultMethod struct {
	source *v9src.FTInfoCmd
}

func (h *FTInfoCmdRawResultMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0, ret1 := h.source.RawResult()
	return data.NewArrayValue([]data.Value{data.NewAnyValue(ret0), data.NewAnyValue(ret1)}), nil
}

func (h *FTInfoCmdRawResultMethod) GetName() string               { return "rawResult" }
func (h *FTInfoCmdRawResultMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *FTInfoCmdRawResultMethod) GetIsStatic() bool             { return true }
func (h *FTInfoCmdRawResultMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *FTInfoCmdRawResultMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *FTInfoCmdRawResultMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
