package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type FTSynDumpCmdFullNameMethod struct {
	source *v9src.FTSynDumpCmd
}

func (h *FTSynDumpCmdFullNameMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.FullName()
	return data.NewAnyValue(ret0), nil
}

func (h *FTSynDumpCmdFullNameMethod) GetName() string               { return "fullName" }
func (h *FTSynDumpCmdFullNameMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *FTSynDumpCmdFullNameMethod) GetIsStatic() bool             { return true }
func (h *FTSynDumpCmdFullNameMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *FTSynDumpCmdFullNameMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *FTSynDumpCmdFullNameMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
