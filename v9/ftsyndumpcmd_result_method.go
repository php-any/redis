package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type FTSynDumpCmdResultMethod struct {
	source *v9src.FTSynDumpCmd
}

func (h *FTSynDumpCmdResultMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0, ret1 := h.source.Result()
	return data.NewArrayValue([]data.Value{data.NewAnyValue(ret0), data.NewAnyValue(ret1)}), nil
}

func (h *FTSynDumpCmdResultMethod) GetName() string               { return "result" }
func (h *FTSynDumpCmdResultMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *FTSynDumpCmdResultMethod) GetIsStatic() bool             { return true }
func (h *FTSynDumpCmdResultMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *FTSynDumpCmdResultMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *FTSynDumpCmdResultMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
