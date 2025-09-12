package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type CmdIntMethod struct {
	source *v9src.Cmd
}

func (h *CmdIntMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0, ret1 := h.source.Int()
	return data.NewArrayValue([]data.Value{data.NewAnyValue(ret0), data.NewAnyValue(ret1)}), nil
}

func (h *CmdIntMethod) GetName() string               { return "int" }
func (h *CmdIntMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *CmdIntMethod) GetIsStatic() bool             { return true }
func (h *CmdIntMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *CmdIntMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *CmdIntMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
