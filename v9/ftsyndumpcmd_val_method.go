package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type FTSynDumpCmdValMethod struct {
	source *v9src.FTSynDumpCmd
}

func (h *FTSynDumpCmdValMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Val()
	return data.NewAnyValue(ret0), nil
}

func (h *FTSynDumpCmdValMethod) GetName() string               { return "val" }
func (h *FTSynDumpCmdValMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *FTSynDumpCmdValMethod) GetIsStatic() bool             { return true }
func (h *FTSynDumpCmdValMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *FTSynDumpCmdValMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *FTSynDumpCmdValMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
