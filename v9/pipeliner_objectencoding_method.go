package v9

import (
	"fmt"
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

type PipelinerObjectEncodingMethod struct {
	source v9src.Pipeliner
}

func (h *PipelinerObjectEncodingMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	param1, err := utils.ConvertFromIndex[string](ctx, 0)
	if err != nil {
		return nil, data.NewErrorThrow(nil, fmt.Errorf("参数转换失败: %v", err))
	}

	ret0 := h.source.ObjectEncoding(ctx.GoContext(), param1)
	return data.NewClassValue(NewStringCmdClassFrom(ret0), ctx), nil
}

func (h *PipelinerObjectEncodingMethod) GetName() string            { return "objectEncoding" }
func (h *PipelinerObjectEncodingMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *PipelinerObjectEncodingMethod) GetIsStatic() bool          { return true }
func (h *PipelinerObjectEncodingMethod) GetParams() []data.GetValue {
	return []data.GetValue{
		node.NewParameter(nil, "param1", 0, nil, nil),
	}
}
func (h *PipelinerObjectEncodingMethod) GetVariables() []data.Variable {
	return []data.Variable{
		node.NewVariable(nil, "param1", 0, nil),
	}
}
func (h *PipelinerObjectEncodingMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
