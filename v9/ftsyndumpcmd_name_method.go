package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type FTSynDumpCmdNameMethod struct {
	source *v9src.FTSynDumpCmd
}

func (h *FTSynDumpCmdNameMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Name()
	return data.NewAnyValue(ret0), nil
}

func (h *FTSynDumpCmdNameMethod) GetName() string               { return "name" }
func (h *FTSynDumpCmdNameMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *FTSynDumpCmdNameMethod) GetIsStatic() bool             { return true }
func (h *FTSynDumpCmdNameMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *FTSynDumpCmdNameMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *FTSynDumpCmdNameMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
