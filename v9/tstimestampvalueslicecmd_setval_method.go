package v9

import (
	"fmt"
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

type TSTimestampValueSliceCmdSetValMethod struct {
	source *v9src.TSTimestampValueSliceCmd
}

func (h *TSTimestampValueSliceCmdSetValMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	param0, err := utils.ConvertFromIndex[[]v9src.TSTimestampValue](ctx, 0)
	if err != nil {
		return nil, data.NewErrorThrow(nil, fmt.Errorf("参数转换失败: %v", err))
	}

	h.source.SetVal(param0)
	return nil, nil
}

func (h *TSTimestampValueSliceCmdSetValMethod) GetName() string { return "setVal" }
func (h *TSTimestampValueSliceCmdSetValMethod) GetModifier() data.Modifier {
	return data.ModifierPublic
}
func (h *TSTimestampValueSliceCmdSetValMethod) GetIsStatic() bool { return true }
func (h *TSTimestampValueSliceCmdSetValMethod) GetParams() []data.GetValue {
	return []data.GetValue{
		node.NewParameter(nil, "param0", 0, nil, nil),
	}
}
func (h *TSTimestampValueSliceCmdSetValMethod) GetVariables() []data.Variable {
	return []data.Variable{
		node.NewVariable(nil, "param0", 0, nil),
	}
}
func (h *TSTimestampValueSliceCmdSetValMethod) GetReturnType() data.Types {
	return data.NewBaseType("void")
}
