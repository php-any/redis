package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type FTSpellCheckCmdRawResultMethod struct {
	source *v9src.FTSpellCheckCmd
}

func (h *FTSpellCheckCmdRawResultMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0, ret1 := h.source.RawResult()
	return data.NewArrayValue([]data.Value{data.NewAnyValue(ret0), data.NewAnyValue(ret1)}), nil
}

func (h *FTSpellCheckCmdRawResultMethod) GetName() string               { return "rawResult" }
func (h *FTSpellCheckCmdRawResultMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *FTSpellCheckCmdRawResultMethod) GetIsStatic() bool             { return true }
func (h *FTSpellCheckCmdRawResultMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *FTSpellCheckCmdRawResultMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *FTSpellCheckCmdRawResultMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
