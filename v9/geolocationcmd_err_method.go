package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type GeoLocationCmdErrMethod struct {
	source *v9src.GeoLocationCmd
}

func (h *GeoLocationCmdErrMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Err()
	return data.NewAnyValue(ret0), nil
}

func (h *GeoLocationCmdErrMethod) GetName() string               { return "err" }
func (h *GeoLocationCmdErrMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *GeoLocationCmdErrMethod) GetIsStatic() bool             { return true }
func (h *GeoLocationCmdErrMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *GeoLocationCmdErrMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *GeoLocationCmdErrMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
