package v9

import (
	"fmt"
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

type MapStringStringCmdScanMethod struct {
	source *v9src.MapStringStringCmd
}

func (h *MapStringStringCmdScanMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	param0, err := utils.ConvertFromIndex[interface{}](ctx, 0)
	if err != nil {
		return nil, data.NewErrorThrow(nil, fmt.Errorf("参数转换失败: %v", err))
	}

	ret0 := h.source.Scan(param0)
	return data.NewAnyValue(ret0), nil
}

func (h *MapStringStringCmdScanMethod) GetName() string            { return "scan" }
func (h *MapStringStringCmdScanMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *MapStringStringCmdScanMethod) GetIsStatic() bool          { return true }
func (h *MapStringStringCmdScanMethod) GetParams() []data.GetValue {
	return []data.GetValue{
		node.NewParameter(nil, "param0", 0, nil, nil),
	}
}
func (h *MapStringStringCmdScanMethod) GetVariables() []data.Variable {
	return []data.Variable{
		node.NewVariable(nil, "param0", 0, nil),
	}
}
func (h *MapStringStringCmdScanMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
