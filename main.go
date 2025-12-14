package main

import (
	"device/sam"
	"fmt"
	"machine"
	"time"
	"unsafe"

	dma "github.com/sago35/tinygo-dma"
)

func wait_Serial() {
	time.Sleep(5 * time.Second)
}

func main() {
	wait_Serial()

	triggerPin := machine.D7
	triggerPin.Configure(machine.PinConfig{Mode: machine.PinOutput})
	triggerPin.Low()

	spi0 := machine.SPI0
	spi0.Configure(machine.SPIConfig{
		SCK:       machine.SPI0_SCK_PIN,
		SDO:       machine.SPI0_SDO_PIN,
		SDI:       machine.SPI0_SDI_PIN,
		Frequency: 400000,
	})

	from := make([]byte, 320*240)
	for i := range from {
		from[i] = byte(i % 256)
	}

	dmatx := dma.NewDMA(func(d *dma.DMA) {})
	dmatx.SetTrigger(dma.DMAC_CHANNEL_CHCTRLA_TRIGSRC_SERCOM5_TX)
	dmatx.SetTriggerAction(sam.DMAC_CHANNEL_CHCTRLA_TRIGACT_BURST)

	desc := dmatx.GetDescriptor()
	desc.UpdateDescriptor(dma.DescriptorConfig{
		SRC:    unsafe.Pointer(&from[0]),
		DST:    unsafe.Pointer(&spi0.Bus.DATA.Reg),
		SRCINC: dma.DMAC_SRAM_BTCTRL_SRCINC_ENABLE,
		DSTINC: dma.DMAC_SRAM_BTCTRL_DSTINC_DISABLE,
		SIZE:   uint32(len(from)), // Total size of DMA transfer
	})

	triggerPin.Low()
	for {
		triggerPin.Toggle()
		s := time.Now()

		// SPI 送信(DMA 有り)
		// dmatx.Start()
		// dmatx.Wait()

		// SPI 送信(DMA 無し)
		spi0.Tx(from, nil)

		e := time.Now()

		fmt.Printf("%d us\r\n", e.Sub(s).Microseconds())
	}
}
