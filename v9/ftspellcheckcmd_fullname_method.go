package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type FTSpellCheckCmdFullNameMethod struct {
	source *v9src.FTSpellCheckCmd
}

func (h *FTSpellCheckCmdFullNameMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.FullName()
	return data.NewAnyValue(ret0), nil
}

func (h *FTSpellCheckCmdFullNameMethod) GetName() string               { return "fullName" }
func (h *FTSpellCheckCmdFullNameMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *FTSpellCheckCmdFullNameMethod) GetIsStatic() bool             { return true }
func (h *FTSpellCheckCmdFullNameMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *FTSpellCheckCmdFullNameMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *FTSpellCheckCmdFullNameMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
