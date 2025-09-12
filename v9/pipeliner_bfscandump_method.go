package v9

import (
	"fmt"
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

type PipelinerBFScanDumpMethod struct {
	source v9src.Pipeliner
}

func (h *PipelinerBFScanDumpMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	param1, err := utils.ConvertFromIndex[string](ctx, 0)
	if err != nil {
		return nil, data.NewErrorThrow(nil, fmt.Errorf("参数转换失败: %v", err))
	}
	param2, err := utils.ConvertFromIndex[int64](ctx, 1)
	if err != nil {
		return nil, data.NewErrorThrow(nil, fmt.Errorf("参数转换失败: %v", err))
	}

	ret0 := h.source.BFScanDump(ctx.GoContext(), param1, param2)
	return data.NewClassValue(NewScanDumpCmdClassFrom(ret0), ctx), nil
}

func (h *PipelinerBFScanDumpMethod) GetName() string            { return "bFScanDump" }
func (h *PipelinerBFScanDumpMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *PipelinerBFScanDumpMethod) GetIsStatic() bool          { return true }
func (h *PipelinerBFScanDumpMethod) GetParams() []data.GetValue {
	return []data.GetValue{
		node.NewParameter(nil, "param1", 0, nil, nil),
		node.NewParameter(nil, "param2", 1, nil, nil),
	}
}
func (h *PipelinerBFScanDumpMethod) GetVariables() []data.Variable {
	return []data.Variable{
		node.NewVariable(nil, "param1", 0, nil),
		node.NewVariable(nil, "param2", 1, nil),
	}
}
func (h *PipelinerBFScanDumpMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
