package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type GeoSearchLocationCmdStringMethod struct {
	source *v9src.GeoSearchLocationCmd
}

func (h *GeoSearchLocationCmdStringMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.String()
	return data.NewAnyValue(ret0), nil
}

func (h *GeoSearchLocationCmdStringMethod) GetName() string               { return "string" }
func (h *GeoSearchLocationCmdStringMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *GeoSearchLocationCmdStringMethod) GetIsStatic() bool             { return true }
func (h *GeoSearchLocationCmdStringMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *GeoSearchLocationCmdStringMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *GeoSearchLocationCmdStringMethod) GetReturnType() data.Types {
	return data.NewBaseType("void")
}
