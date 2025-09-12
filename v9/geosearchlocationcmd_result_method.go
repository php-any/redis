package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type GeoSearchLocationCmdResultMethod struct {
	source *v9src.GeoSearchLocationCmd
}

func (h *GeoSearchLocationCmdResultMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0, ret1 := h.source.Result()
	return data.NewArrayValue([]data.Value{data.NewAnyValue(ret0), data.NewAnyValue(ret1)}), nil
}

func (h *GeoSearchLocationCmdResultMethod) GetName() string               { return "result" }
func (h *GeoSearchLocationCmdResultMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *GeoSearchLocationCmdResultMethod) GetIsStatic() bool             { return true }
func (h *GeoSearchLocationCmdResultMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *GeoSearchLocationCmdResultMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *GeoSearchLocationCmdResultMethod) GetReturnType() data.Types {
	return data.NewBaseType("void")
}
