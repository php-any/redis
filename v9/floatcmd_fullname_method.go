package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type FloatCmdFullNameMethod struct {
	source *v9src.FloatCmd
}

func (h *FloatCmdFullNameMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.FullName()
	return data.NewAnyValue(ret0), nil
}

func (h *FloatCmdFullNameMethod) GetName() string               { return "fullName" }
func (h *FloatCmdFullNameMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *FloatCmdFullNameMethod) GetIsStatic() bool             { return true }
func (h *FloatCmdFullNameMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *FloatCmdFullNameMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *FloatCmdFullNameMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
