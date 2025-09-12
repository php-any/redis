package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type GeoSearchLocationCmdFullNameMethod struct {
	source *v9src.GeoSearchLocationCmd
}

func (h *GeoSearchLocationCmdFullNameMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.FullName()
	return data.NewAnyValue(ret0), nil
}

func (h *GeoSearchLocationCmdFullNameMethod) GetName() string               { return "fullName" }
func (h *GeoSearchLocationCmdFullNameMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *GeoSearchLocationCmdFullNameMethod) GetIsStatic() bool             { return true }
func (h *GeoSearchLocationCmdFullNameMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *GeoSearchLocationCmdFullNameMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *GeoSearchLocationCmdFullNameMethod) GetReturnType() data.Types {
	return data.NewBaseType("void")
}
