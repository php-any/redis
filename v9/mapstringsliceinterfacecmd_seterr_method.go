package v9

import (
	"fmt"
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

type MapStringSliceInterfaceCmdSetErrMethod struct {
	source *v9src.MapStringSliceInterfaceCmd
}

func (h *MapStringSliceInterfaceCmdSetErrMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	param0, err := utils.ConvertFromIndex[error](ctx, 0)
	if err != nil {
		return nil, data.NewErrorThrow(nil, fmt.Errorf("参数转换失败: %v", err))
	}

	h.source.SetErr(param0)
	return nil, nil
}

func (h *MapStringSliceInterfaceCmdSetErrMethod) GetName() string { return "setErr" }
func (h *MapStringSliceInterfaceCmdSetErrMethod) GetModifier() data.Modifier {
	return data.ModifierPublic
}
func (h *MapStringSliceInterfaceCmdSetErrMethod) GetIsStatic() bool { return true }
func (h *MapStringSliceInterfaceCmdSetErrMethod) GetParams() []data.GetValue {
	return []data.GetValue{
		node.NewParameter(nil, "param0", 0, nil, nil),
	}
}
func (h *MapStringSliceInterfaceCmdSetErrMethod) GetVariables() []data.Variable {
	return []data.Variable{
		node.NewVariable(nil, "param0", 0, nil),
	}
}
func (h *MapStringSliceInterfaceCmdSetErrMethod) GetReturnType() data.Types {
	return data.NewBaseType("void")
}
