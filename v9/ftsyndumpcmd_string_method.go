package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type FTSynDumpCmdStringMethod struct {
	source *v9src.FTSynDumpCmd
}

func (h *FTSynDumpCmdStringMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.String()
	return data.NewAnyValue(ret0), nil
}

func (h *FTSynDumpCmdStringMethod) GetName() string               { return "string" }
func (h *FTSynDumpCmdStringMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *FTSynDumpCmdStringMethod) GetIsStatic() bool             { return true }
func (h *FTSynDumpCmdStringMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *FTSynDumpCmdStringMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *FTSynDumpCmdStringMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
