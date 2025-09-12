package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type GeoLocationCmdResultMethod struct {
	source *v9src.GeoLocationCmd
}

func (h *GeoLocationCmdResultMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0, ret1 := h.source.Result()
	return data.NewArrayValue([]data.Value{data.NewAnyValue(ret0), data.NewAnyValue(ret1)}), nil
}

func (h *GeoLocationCmdResultMethod) GetName() string               { return "result" }
func (h *GeoLocationCmdResultMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *GeoLocationCmdResultMethod) GetIsStatic() bool             { return true }
func (h *GeoLocationCmdResultMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *GeoLocationCmdResultMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *GeoLocationCmdResultMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
