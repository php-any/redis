package v9

import (
	"fmt"
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

type ConnTDigestCreateWithCompressionMethod struct {
	source *v9src.Conn
}

func (h *ConnTDigestCreateWithCompressionMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	param1, err := utils.ConvertFromIndex[string](ctx, 0)
	if err != nil {
		return nil, data.NewErrorThrow(nil, fmt.Errorf("参数转换失败: %v", err))
	}
	param2, err := utils.ConvertFromIndex[int64](ctx, 1)
	if err != nil {
		return nil, data.NewErrorThrow(nil, fmt.Errorf("参数转换失败: %v", err))
	}

	ret0 := h.source.TDigestCreateWithCompression(ctx.GoContext(), param1, param2)
	return data.NewClassValue(NewStatusCmdClassFrom(ret0), ctx), nil
}

func (h *ConnTDigestCreateWithCompressionMethod) GetName() string {
	return "tDigestCreateWithCompression"
}
func (h *ConnTDigestCreateWithCompressionMethod) GetModifier() data.Modifier {
	return data.ModifierPublic
}
func (h *ConnTDigestCreateWithCompressionMethod) GetIsStatic() bool { return true }
func (h *ConnTDigestCreateWithCompressionMethod) GetParams() []data.GetValue {
	return []data.GetValue{
		node.NewParameter(nil, "param1", 0, nil, nil),
		node.NewParameter(nil, "param2", 1, nil, nil),
	}
}
func (h *ConnTDigestCreateWithCompressionMethod) GetVariables() []data.Variable {
	return []data.Variable{
		node.NewVariable(nil, "param1", 0, nil),
		node.NewVariable(nil, "param2", 1, nil),
	}
}
func (h *ConnTDigestCreateWithCompressionMethod) GetReturnType() data.Types {
	return data.NewBaseType("void")
}
