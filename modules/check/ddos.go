package check

import (
	"github.com/zhanghefan123/fabric-zeusnet/bft_related"
	"github.com/zhanghefan123/fabric-zeusnet/modules/intf"
	"time"
)

type DefenceDdosModule struct {
	Name            string  // 模块名称
	LastRecvBytes   int64   // 上一次接收到的字节的数量
	InterfaceName   string  // 监控的接口的名称
	DdosWarningRate float64 // DDoS 报警速率
}

// NewDefenceDdosModule 创建新的 DDos 防御模块
func NewDefenceDdosModule(InterfaceName string, DdosWarningRate float64) *DefenceDdosModule {
	return &DefenceDdosModule{
		Name:            "DefenceDdosModule",
		LastRecvBytes:   0,
		InterfaceName:   InterfaceName,
		DdosWarningRate: DdosWarningRate,
	}
}

// CheckIfUnderDdosPeriodically 进行周期性的是否遭受 Ddos 攻击的检测
func (d *DefenceDdosModule) CheckIfUnderDdosPeriodically() {
	for {
		// 如果发生了 ddos 攻击, 那么就广播 LeaderStepDown 消息
		if d.CheckIfUnderDdos(d.InterfaceName) {
			isLeaderStepDown := bft_related.ConsensusController.ViewChanger.LeaderStepDown
			if !isLeaderStepDown {
				bft_related.ConsensusController.ViewChanger.StartLeaderStepDown()
				bft_related.ConsensusController.RequestPool.PrintAllRequests()
				bft_related.ConsensusController.ViewChanger.LeaderStepDown = true
			} else {
				bft_related.ConsensusController.RequestPool.PrintAllRequests()
			}
		} else {
			if bft_related.ConsensusController != nil {
				isLeaderStepDown := bft_related.ConsensusController.ViewChanger.LeaderStepDown
				if isLeaderStepDown {
					bft_related.ConsensusController.ViewChanger.ChangeToNotAttacked <- struct{}{}
				}
				bft_related.ConsensusController.RequestPool.PrintAllRequests()
				bft_related.ConsensusController.ViewChanger.LeaderStepDown = false
			}
		}
		time.Sleep(time.Second)
	}
}

// CheckIfUnderDdos 检测是否遭受到 Ddos 攻击
func (d *DefenceDdosModule) CheckIfUnderDdos(interfaceName string) bool {
	var currentRecvBytes int64 // 本次收到的数据量
	var delta int64            // 数据量的差值
	var dataRate float64       // 数据速率
	currentRecvBytes = intf.GetRxRecv(interfaceName)
	delta = currentRecvBytes - d.LastRecvBytes  // 更新差值
	dataRate = float64(delta) / 1024.0 / 1024.0 // 更新速率
	d.LastRecvBytes = currentRecvBytes          // 更新上次收到的数据量
	// fmt.Printf("data rate: %f, ddos warning rate: %f\n", dataRate, d.DdosWarningRate)
	if dataRate > d.DdosWarningRate {
		return true
	} else {
		return false
	}
}
