package v9

import (
	"fmt"
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

type SearchBuilderGeoFilterMethod struct {
	source *v9src.SearchBuilder
}

func (h *SearchBuilderGeoFilterMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	param0, err := utils.ConvertFromIndex[string](ctx, 0)
	if err != nil {
		return nil, data.NewErrorThrow(nil, fmt.Errorf("参数转换失败: %v", err))
	}
	param1, err := utils.ConvertFromIndex[float64](ctx, 1)
	if err != nil {
		return nil, data.NewErrorThrow(nil, fmt.Errorf("参数转换失败: %v", err))
	}
	param2, err := utils.ConvertFromIndex[float64](ctx, 2)
	if err != nil {
		return nil, data.NewErrorThrow(nil, fmt.Errorf("参数转换失败: %v", err))
	}
	param3, err := utils.ConvertFromIndex[float64](ctx, 3)
	if err != nil {
		return nil, data.NewErrorThrow(nil, fmt.Errorf("参数转换失败: %v", err))
	}
	param4, err := utils.ConvertFromIndex[string](ctx, 4)
	if err != nil {
		return nil, data.NewErrorThrow(nil, fmt.Errorf("参数转换失败: %v", err))
	}

	ret0 := h.source.GeoFilter(param0, param1, param2, param3, param4)
	return data.NewClassValue(NewSearchBuilderClassFrom(ret0), ctx), nil
}

func (h *SearchBuilderGeoFilterMethod) GetName() string            { return "geoFilter" }
func (h *SearchBuilderGeoFilterMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *SearchBuilderGeoFilterMethod) GetIsStatic() bool          { return true }
func (h *SearchBuilderGeoFilterMethod) GetParams() []data.GetValue {
	return []data.GetValue{
		node.NewParameter(nil, "param0", 0, nil, nil),
		node.NewParameter(nil, "param1", 1, nil, nil),
		node.NewParameter(nil, "param2", 2, nil, nil),
		node.NewParameter(nil, "param3", 3, nil, nil),
		node.NewParameter(nil, "param4", 4, nil, nil),
	}
}
func (h *SearchBuilderGeoFilterMethod) GetVariables() []data.Variable {
	return []data.Variable{
		node.NewVariable(nil, "param0", 0, nil),
		node.NewVariable(nil, "param1", 1, nil),
		node.NewVariable(nil, "param2", 2, nil),
		node.NewVariable(nil, "param3", 3, nil),
		node.NewVariable(nil, "param4", 4, nil),
	}
}
func (h *SearchBuilderGeoFilterMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
