package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type FTSpellCheckCmdErrMethod struct {
	source *v9src.FTSpellCheckCmd
}

func (h *FTSpellCheckCmdErrMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Err()
	return data.NewAnyValue(ret0), nil
}

func (h *FTSpellCheckCmdErrMethod) GetName() string               { return "err" }
func (h *FTSpellCheckCmdErrMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *FTSpellCheckCmdErrMethod) GetIsStatic() bool             { return true }
func (h *FTSpellCheckCmdErrMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *FTSpellCheckCmdErrMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *FTSpellCheckCmdErrMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
