package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type FTSynDumpCmdErrMethod struct {
	source *v9src.FTSynDumpCmd
}

func (h *FTSynDumpCmdErrMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Err()
	return data.NewAnyValue(ret0), nil
}

func (h *FTSynDumpCmdErrMethod) GetName() string               { return "err" }
func (h *FTSynDumpCmdErrMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *FTSynDumpCmdErrMethod) GetIsStatic() bool             { return true }
func (h *FTSynDumpCmdErrMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *FTSynDumpCmdErrMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *FTSynDumpCmdErrMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
