package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type StatusCmdFullNameMethod struct {
	source *v9src.StatusCmd
}

func (h *StatusCmdFullNameMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.FullName()
	return data.NewAnyValue(ret0), nil
}

func (h *StatusCmdFullNameMethod) GetName() string               { return "fullName" }
func (h *StatusCmdFullNameMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *StatusCmdFullNameMethod) GetIsStatic() bool             { return true }
func (h *StatusCmdFullNameMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *StatusCmdFullNameMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *StatusCmdFullNameMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
