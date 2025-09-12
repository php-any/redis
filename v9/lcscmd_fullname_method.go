package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type LCSCmdFullNameMethod struct {
	source *v9src.LCSCmd
}

func (h *LCSCmdFullNameMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.FullName()
	return data.NewAnyValue(ret0), nil
}

func (h *LCSCmdFullNameMethod) GetName() string               { return "fullName" }
func (h *LCSCmdFullNameMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *LCSCmdFullNameMethod) GetIsStatic() bool             { return true }
func (h *LCSCmdFullNameMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *LCSCmdFullNameMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *LCSCmdFullNameMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
