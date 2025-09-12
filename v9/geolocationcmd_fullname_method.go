package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type GeoLocationCmdFullNameMethod struct {
	source *v9src.GeoLocationCmd
}

func (h *GeoLocationCmdFullNameMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.FullName()
	return data.NewAnyValue(ret0), nil
}

func (h *GeoLocationCmdFullNameMethod) GetName() string               { return "fullName" }
func (h *GeoLocationCmdFullNameMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *GeoLocationCmdFullNameMethod) GetIsStatic() bool             { return true }
func (h *GeoLocationCmdFullNameMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *GeoLocationCmdFullNameMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *GeoLocationCmdFullNameMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
