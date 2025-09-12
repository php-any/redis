package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type XInfoStreamCmdFullNameMethod struct {
	source *v9src.XInfoStreamCmd
}

func (h *XInfoStreamCmdFullNameMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.FullName()
	return data.NewAnyValue(ret0), nil
}

func (h *XInfoStreamCmdFullNameMethod) GetName() string               { return "fullName" }
func (h *XInfoStreamCmdFullNameMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *XInfoStreamCmdFullNameMethod) GetIsStatic() bool             { return true }
func (h *XInfoStreamCmdFullNameMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *XInfoStreamCmdFullNameMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *XInfoStreamCmdFullNameMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
