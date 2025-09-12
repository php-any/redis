package v9

import (
	"fmt"
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

type ConnZRemRangeByLexMethod struct {
	source *v9src.Conn
}

func (h *ConnZRemRangeByLexMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	param1, err := utils.ConvertFromIndex[string](ctx, 0)
	if err != nil {
		return nil, data.NewErrorThrow(nil, fmt.Errorf("参数转换失败: %v", err))
	}
	param2, err := utils.ConvertFromIndex[string](ctx, 1)
	if err != nil {
		return nil, data.NewErrorThrow(nil, fmt.Errorf("参数转换失败: %v", err))
	}
	param3, err := utils.ConvertFromIndex[string](ctx, 2)
	if err != nil {
		return nil, data.NewErrorThrow(nil, fmt.Errorf("参数转换失败: %v", err))
	}

	ret0 := h.source.ZRemRangeByLex(ctx.GoContext(), param1, param2, param3)
	return data.NewClassValue(NewIntCmdClassFrom(ret0), ctx), nil
}

func (h *ConnZRemRangeByLexMethod) GetName() string            { return "zRemRangeByLex" }
func (h *ConnZRemRangeByLexMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *ConnZRemRangeByLexMethod) GetIsStatic() bool          { return true }
func (h *ConnZRemRangeByLexMethod) GetParams() []data.GetValue {
	return []data.GetValue{
		node.NewParameter(nil, "param1", 0, nil, nil),
		node.NewParameter(nil, "param2", 1, nil, nil),
		node.NewParameter(nil, "param3", 2, nil, nil),
	}
}
func (h *ConnZRemRangeByLexMethod) GetVariables() []data.Variable {
	return []data.Variable{
		node.NewVariable(nil, "param1", 0, nil),
		node.NewVariable(nil, "param2", 1, nil),
		node.NewVariable(nil, "param3", 2, nil),
	}
}
func (h *ConnZRemRangeByLexMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
