package v9

import (
	"fmt"
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

type ConnGeoSearchLocationMethod struct {
	source *v9src.Conn
}

func (h *ConnGeoSearchLocationMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	param1, err := utils.ConvertFromIndex[string](ctx, 0)
	if err != nil {
		return nil, data.NewErrorThrow(nil, fmt.Errorf("参数转换失败: %v", err))
	}
	param2, err := utils.ConvertFromIndex[*v9src.GeoSearchLocationQuery](ctx, 1)
	if err != nil {
		return nil, data.NewErrorThrow(nil, fmt.Errorf("参数转换失败: %v", err))
	}

	ret0 := h.source.GeoSearchLocation(ctx.GoContext(), param1, param2)
	return data.NewClassValue(NewGeoSearchLocationCmdClassFrom(ret0), ctx), nil
}

func (h *ConnGeoSearchLocationMethod) GetName() string            { return "geoSearchLocation" }
func (h *ConnGeoSearchLocationMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *ConnGeoSearchLocationMethod) GetIsStatic() bool          { return true }
func (h *ConnGeoSearchLocationMethod) GetParams() []data.GetValue {
	return []data.GetValue{
		node.NewParameter(nil, "param1", 0, nil, nil),
		node.NewParameter(nil, "param2", 1, nil, nil),
	}
}
func (h *ConnGeoSearchLocationMethod) GetVariables() []data.Variable {
	return []data.Variable{
		node.NewVariable(nil, "param1", 0, nil),
		node.NewVariable(nil, "param2", 1, nil),
	}
}
func (h *ConnGeoSearchLocationMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
