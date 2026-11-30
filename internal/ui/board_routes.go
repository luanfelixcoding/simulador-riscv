package desktop

import (
	"math"

	"simriscv/internal/visual"
)

const (
	wireAddress   = "address"
	wireData      = "data"
	wireControl   = "signal"
	wireInterrupt = "irq signal"

	cornerRadius = 14
	curveSteps   = 8
)

type anchor struct {
	visual.Point
	junction bool
}

func (a anchor) pontoEmX(x float64) visual.Point { return visual.Point{X: x, Y: a.Y} }
func (a anchor) pontoEmY(y float64) visual.Point { return visual.Point{X: a.X, Y: y} }

type boardRoute struct {
	id, kind string
	from, to anchor
	bends    []visual.Point
}

func conectar(id, kind string, from, to anchor, bends ...visual.Point) boardRoute {
	return boardRoute{id: id, kind: kind, from: from, to: to, bends: bends}
}

func rotasQuadro(l boardLayout) []boardRoute {
	pcFetch, pcSequential, pcUpdate := l.pc.direita(65), l.pc.base(132), l.pc.base(86)
	irInstruction, irRegisters, irImmediate := l.ir.direita(90), l.ir.base(110), l.ir.base(200)
	controlMemory, controlIRQ := l.control.direita(150), l.control.direita(102)
	controlSave, controlRestore := l.control.topo(95), l.control.esquerda(115)
	controlIRQOut, nextIRQ := l.control.base(205), l.next.topo(185)

	regsDecode, regsWrite := l.regs.topo(185), l.regs.base(185)
	aluOperandA, aluOperandB, aluImmediate := l.alu.esquerda(75), l.alu.esquerda(155), l.alu.topo(50)
	aluResult, aluAddress := l.alu.direita(85), l.alu.direita(145)
	cmpOperandA, cmpOperandB, cmpResult := l.cmp.esquerda(40), l.cmp.esquerda(97), l.cmp.direita(70)
	portaRegistrador := func(destination anchor) anchor {
		return l.regs.direita(float32(destination.Y) - l.regs.y)
	}
	regsStore := l.regs.direita(410)
	nextSequential, nextCompare, nextUpdate := l.next.topo(110), l.next.esquerda(135), l.next.esquerda(35)
	writeALU, writeMemory, writeRegisters := l.write.esquerda(35), l.write.direita(65), l.write.base(115)

	ramFetch, ramAddress := l.ram.esquerda(70), l.ram.esquerda(112)
	ramInstruction, ramRead, ramWrite, ramControl := l.ram.esquerda(157), l.ram.esquerda(200), l.ram.esquerda(245), l.ram.esquerda(290)
	vramAddress, vramRead, vramWrite, vramControl := l.vram.esquerda(64), l.vram.esquerda(108), l.vram.esquerda(145), l.vram.esquerda(180)
	ioAddress, ioRead, ioWrite, ioControl := l.io.esquerda(49), l.io.esquerda(90), l.io.esquerda(133), l.io.esquerda(178)
	timerIRQ, contextSave, contextRestore := l.timer.direita(80), l.context.esquerda(65), l.context.esquerda(103)

	const (
		// Perimeter and channels between the CPU and peripherals.
		fetchY       = 62
		saveY        = 98
		restoreY     = 334
		updateY      = 373
		sequentialY  = 413
		decodeY      = 453
		instructionY = 480
		addressY     = 747
		writebackY   = 994
		storeY       = 1050

		irqX         = 1268
		controlX     = 1324
		addressX     = 1380
		readX        = 1436
		instructionX = 1486
		writeX       = 1528
		fetchX       = 1565
	)

	addressBus := anchor{Point: visual.Point{X: addressX, Y: addressY}, junction: true}
	readBus := anchor{Point: writeMemory.pontoEmX(readX), junction: true}
	writeBus := anchor{Point: visual.Point{X: writeX, Y: storeY}, junction: true}
	controlRAM := anchor{Point: ramControl.pontoEmX(controlX), junction: true}
	controlVRAM := anchor{Point: vramControl.pontoEmX(controlX), junction: true}
	controlIO := anchor{Point: ioControl.pontoEmX(controlX), junction: true}

	return []boardRoute{
		// Instruction fetch has its own ports and paths at the RAM.
		conectar("pc_ram", wireAddress, pcFetch, ramFetch,
			pcFetch.pontoEmX(380), visual.Point{X: 380, Y: fetchY}, visual.Point{X: fetchX, Y: fetchY}, ramFetch.pontoEmX(fetchX)),
		conectar("ram_ir", wireData, ramInstruction, irInstruction,
			ramInstruction.pontoEmX(instructionX), visual.Point{X: instructionX, Y: instructionY},
			visual.Point{X: 808, Y: instructionY}, irInstruction.pontoEmX(808)),
		conectar("ir_regs", wireControl, irRegisters, regsDecode, irRegisters.pontoEmY(decodeY), regsDecode.pontoEmY(decodeY)),

		conectar("regs_alu", wireData, portaRegistrador(aluOperandA), aluOperandA),
		conectar("imm_alu", wireData, irImmediate, aluImmediate),
		conectar("regs_b_alu", wireData, portaRegistrador(aluOperandB), aluOperandB),
		conectar("regs_cmp_a", wireData, portaRegistrador(cmpOperandA), cmpOperandA),
		conectar("regs_cmp_b", wireData, portaRegistrador(cmpOperandB), cmpOperandB),
		conectar("cmp_next", wireControl, cmpResult, nextCompare, cmpResult.pontoEmX(924), nextCompare.pontoEmX(924)),
		conectar("alu_wb", wireData, aluResult, writeALU, aluResult.pontoEmX(870), writeALU.pontoEmX(870)),
		conectar("wb_regs", wireData, writeRegisters, regsWrite, writeRegisters.pontoEmY(writebackY), regsWrite.pontoEmY(writebackY)),
		conectar("pc_next", wireAddress, pcSequential, nextSequential, pcSequential.pontoEmY(sequentialY), nextSequential.pontoEmY(sequentialY)),
		conectar("next_pc", wireAddress, nextUpdate, pcUpdate,
			nextUpdate.pontoEmX(930), visual.Point{X: 930, Y: updateY}, pcUpdate.pontoEmY(updateY)),

		// Shared branches of the same bus converge on a common junction.
		conectar("alu_addr", wireAddress, aluAddress, addressBus,
			aluAddress.pontoEmX(898), visual.Point{X: 898, Y: addressY}),
		conectar("addr_ram", wireAddress, addressBus, ramAddress, ramAddress.pontoEmX(addressX)),
		conectar("addr_vram", wireAddress, addressBus, vramAddress, vramAddress.pontoEmX(addressX)),
		conectar("addr_io", wireAddress, addressBus, ioAddress, ioAddress.pontoEmX(addressX)),
		conectar("cpu_data", wireData, regsStore, writeBus, regsStore.pontoEmX(484), visual.Point{X: 484, Y: storeY}),
		conectar("data_ram", wireData, writeBus, ramWrite, ramWrite.pontoEmX(writeX)),
		conectar("data_vram", wireData, writeBus, vramWrite, vramWrite.pontoEmX(writeX)),
		conectar("data_io", wireData, writeBus, ioWrite, ioWrite.pontoEmX(writeX)),
		conectar("ram_data", wireData, ramRead, readBus, ramRead.pontoEmX(readX)),
		conectar("vram_data", wireData, vramRead, readBus, vramRead.pontoEmX(readX)),
		conectar("io_data", wireData, ioRead, readBus, ioRead.pontoEmX(readX)),
		conectar("data_wb", wireData, readBus, writeMemory),
		conectar("control_mem", wireControl, controlMemory, controlIO, controlMemory.pontoEmX(controlX)),
		conectar("ctrl_ram", wireControl, controlRAM, ramControl),
		conectar("ctrl_vram", wireControl, controlVRAM, vramControl),
		conectar("ctrl_io", wireControl, controlIO, ioControl),

		conectar("timer_irq", wireInterrupt, timerIRQ, controlIRQ, timerIRQ.pontoEmX(irqX), controlIRQ.pontoEmX(irqX)),
		conectar("irq_control", wireInterrupt, controlIRQOut, nextIRQ),
		conectar("save_context", wireInterrupt, controlSave, contextSave,
			controlSave.pontoEmY(saveY), visual.Point{X: 51, Y: saveY}, contextSave.pontoEmX(51)),
		conectar("restore_context", wireInterrupt, contextRestore, controlRestore,
			contextRestore.pontoEmX(20), visual.Point{X: 20, Y: restoreY}, visual.Point{X: 906, Y: restoreY}, controlRestore.pontoEmX(906)),
	}
}

func (r boardRoute) trajeto() []visual.Point {
	waypoints := append([]visual.Point{r.from.Point}, r.bends...)
	waypoints = append(waypoints, r.to.Point)
	path := []visual.Point{waypoints[0]}
	for i := 1; i < len(waypoints)-1; i++ {
		prev, corner, next := waypoints[i-1], waypoints[i], waypoints[i+1]
		inX, inY := prev.X-corner.X, prev.Y-corner.Y
		outX, outY := next.X-corner.X, next.Y-corner.Y
		if inX*outY == inY*outX {
			path = acrescentarPonto(path, corner)
			continue
		}
		in, out := math.Hypot(inX, inY), math.Hypot(outX, outY)
		radius := min(cornerRadius, in/2, out/2)
		start := visual.Point{X: corner.X + inX*(radius/in), Y: corner.Y + inY*(radius/in)}
		end := visual.Point{X: corner.X + outX*(radius/out), Y: corner.Y + outY*(radius/out)}

		// Use the same sampled curve for the stroke and the moving packet.
		for step := 0; step <= curveSteps; step++ {
			t := float64(step) / curveSteps
			u := 1 - t
			path = acrescentarPonto(path, visual.Point{
				X: u*u*start.X + 2*u*t*corner.X + t*t*end.X,
				Y: u*u*start.Y + 2*u*t*corner.Y + t*t*end.Y,
			})
		}
	}
	return acrescentarPonto(path, r.to.Point)
}

func acrescentarPonto(points []visual.Point, p visual.Point) []visual.Point {
	if points[len(points)-1] == p {
		return points
	}
	return append(points, p)
}
