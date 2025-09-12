package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type InfoCmdFullNameMethod struct {
	source *v9src.InfoCmd
}

func (h *InfoCmdFullNameMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.FullName()
	return data.NewAnyValue(ret0), nil
}

func (h *InfoCmdFullNameMethod) GetName() string               { return "fullName" }
func (h *InfoCmdFullNameMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *InfoCmdFullNameMethod) GetIsStatic() bool             { return true }
func (h *InfoCmdFullNameMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *InfoCmdFullNameMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *InfoCmdFullNameMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
