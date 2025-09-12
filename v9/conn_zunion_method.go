package v9

import (
	"fmt"
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

type ConnZUnionMethod struct {
	source *v9src.Conn
}

func (h *ConnZUnionMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	param1, err := utils.ConvertFromIndex[v9src.ZStore](ctx, 0)
	if err != nil {
		return nil, data.NewErrorThrow(nil, fmt.Errorf("参数转换失败: %v", err))
	}

	ret0 := h.source.ZUnion(ctx.GoContext(), param1)
	return data.NewClassValue(NewStringSliceCmdClassFrom(ret0), ctx), nil
}

func (h *ConnZUnionMethod) GetName() string            { return "zUnion" }
func (h *ConnZUnionMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *ConnZUnionMethod) GetIsStatic() bool          { return true }
func (h *ConnZUnionMethod) GetParams() []data.GetValue {
	return []data.GetValue{
		node.NewParameter(nil, "param1", 0, nil, nil),
	}
}
func (h *ConnZUnionMethod) GetVariables() []data.Variable {
	return []data.Variable{
		node.NewVariable(nil, "param1", 0, nil),
	}
}
func (h *ConnZUnionMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
