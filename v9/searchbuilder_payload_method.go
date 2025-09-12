package v9

import (
	"fmt"
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

type SearchBuilderPayloadMethod struct {
	source *v9src.SearchBuilder
}

func (h *SearchBuilderPayloadMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	param0, err := utils.ConvertFromIndex[string](ctx, 0)
	if err != nil {
		return nil, data.NewErrorThrow(nil, fmt.Errorf("参数转换失败: %v", err))
	}

	ret0 := h.source.Payload(param0)
	return data.NewClassValue(NewSearchBuilderClassFrom(ret0), ctx), nil
}

func (h *SearchBuilderPayloadMethod) GetName() string            { return "payload" }
func (h *SearchBuilderPayloadMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *SearchBuilderPayloadMethod) GetIsStatic() bool          { return true }
func (h *SearchBuilderPayloadMethod) GetParams() []data.GetValue {
	return []data.GetValue{
		node.NewParameter(nil, "param0", 0, nil, nil),
	}
}
func (h *SearchBuilderPayloadMethod) GetVariables() []data.Variable {
	return []data.Variable{
		node.NewVariable(nil, "param0", 0, nil),
	}
}
func (h *SearchBuilderPayloadMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
