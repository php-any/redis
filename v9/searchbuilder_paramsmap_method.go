package v9

import (
	"fmt"
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

type SearchBuilderParamsMapMethod struct {
	source *v9src.SearchBuilder
}

func (h *SearchBuilderParamsMapMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	param0, err := utils.ConvertFromIndex[map[string]interface{}](ctx, 0)
	if err != nil {
		return nil, data.NewErrorThrow(nil, fmt.Errorf("参数转换失败: %v", err))
	}

	ret0 := h.source.ParamsMap(param0)
	return data.NewClassValue(NewSearchBuilderClassFrom(ret0), ctx), nil
}

func (h *SearchBuilderParamsMapMethod) GetName() string            { return "paramsMap" }
func (h *SearchBuilderParamsMapMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *SearchBuilderParamsMapMethod) GetIsStatic() bool          { return true }
func (h *SearchBuilderParamsMapMethod) GetParams() []data.GetValue {
	return []data.GetValue{
		node.NewParameter(nil, "param0", 0, nil, nil),
	}
}
func (h *SearchBuilderParamsMapMethod) GetVariables() []data.Variable {
	return []data.Variable{
		node.NewVariable(nil, "param0", 0, nil),
	}
}
func (h *SearchBuilderParamsMapMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
