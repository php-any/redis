package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type FTSynDumpCmdArgsMethod struct {
	source *v9src.FTSynDumpCmd
}

func (h *FTSynDumpCmdArgsMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Args()
	return data.NewAnyValue(ret0), nil
}

func (h *FTSynDumpCmdArgsMethod) GetName() string               { return "args" }
func (h *FTSynDumpCmdArgsMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *FTSynDumpCmdArgsMethod) GetIsStatic() bool             { return true }
func (h *FTSynDumpCmdArgsMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *FTSynDumpCmdArgsMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *FTSynDumpCmdArgsMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
