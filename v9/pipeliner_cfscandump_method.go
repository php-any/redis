package v9

import (
	"fmt"
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

type PipelinerCFScanDumpMethod struct {
	source v9src.Pipeliner
}

func (h *PipelinerCFScanDumpMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	param1, err := utils.ConvertFromIndex[string](ctx, 0)
	if err != nil {
		return nil, data.NewErrorThrow(nil, fmt.Errorf("参数转换失败: %v", err))
	}
	param2, err := utils.ConvertFromIndex[int64](ctx, 1)
	if err != nil {
		return nil, data.NewErrorThrow(nil, fmt.Errorf("参数转换失败: %v", err))
	}

	ret0 := h.source.CFScanDump(ctx.GoContext(), param1, param2)
	return data.NewClassValue(NewScanDumpCmdClassFrom(ret0), ctx), nil
}

func (h *PipelinerCFScanDumpMethod) GetName() string            { return "cFScanDump" }
func (h *PipelinerCFScanDumpMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *PipelinerCFScanDumpMethod) GetIsStatic() bool          { return true }
func (h *PipelinerCFScanDumpMethod) GetParams() []data.GetValue {
	return []data.GetValue{
		node.NewParameter(nil, "param1", 0, nil, nil),
		node.NewParameter(nil, "param2", 1, nil, nil),
	}
}
func (h *PipelinerCFScanDumpMethod) GetVariables() []data.Variable {
	return []data.Variable{
		node.NewVariable(nil, "param1", 0, nil),
		node.NewVariable(nil, "param2", 1, nil),
	}
}
func (h *PipelinerCFScanDumpMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
