---
title: Running a program without an OS
subtitle: Printing "Hellope"
date: 2026-12-28
series: glassheap
episode: 2
---

It's worth clarifying that the goal of this series is **not** to build a CPU emulator (contrary to how it looks), but rather to understand memory. The emulator offers a powerful primitive, which allows us to visualise how allocators, garbage collectors and memory leaks manifest in the machine's memory. I will start building the visualiser as soon as the emulator can run a simple program.

In the previous episode, [Why on Earth am I building a CPU emulator?](https://doctorschultz.dev/writing/glassheap_is_born), we compiled a simple `guest` program with the intent to print "Hellope!" without the help of the physical machine. The ELF file was compiled, the RAM loaded into my RISC-V emulator, and the first instruction was fetched, decoded and executed.[^1]

### Source of truth

Before moving on, there's two walls that we would quickly run into when implementing instructions: iteration speed and correctness. Trying to eyeball both cases is a path to misery. QEMU offers a source of truth that solves both problems: I can output my own CPU dump and compare it to QEMU's.

```shell
flags=(
	-machine virt                   # Virtual board with RAM at 0x80000000.
    -nographic -bios none           # No display window or firmware.
    -d in_asm,cpu                   # Dump CPU state.
    -accel tcg,one-insn-per-tb=on   # Dump CPU after every instruction.
)
qemu-system-riscv64 -kernel hellope.elf "${flags[@]}" 2> qemu_cpu_dump.txt 
```

Opening `qemu_cpu_dump.txt`:

```
----------------
IN: 
0x00001000:  00000297          auipc                   t0,0                    # 0x1000
...
pc            0000000000001000
...
 x0/zero  0000000000000000 x1/ra    0000000000000000 x2/sp    0000000000000000 x3/gp    0000000000000000
 x4/tp    0000000000000000 x5/t0    0000000000000000 x6/t1    0000000000000000 x7/t2    0000000000000000
 x8/s0    0000000000000000 x9/s1    0000000000000000 x10/a0   0000000000000000 x11/a1   0000000000000000
 x12/a2   0000000000000000 x13/a3   0000000000000000 x14/a4   0000000000000000 x15/a5   0000000000000000
 x16/a6   0000000000000000 x17/a7   0000000000000000 x18/s2   0000000000000000 x19/s3   0000000000000000
 x20/s4   0000000000000000 x21/s5   0000000000000000 x22/s6   0000000000000000 x23/s7   0000000000000000
 x24/s8   0000000000000000 x25/s9   0000000000000000 x26/s10  0000000000000000 x27/s11  0000000000000000
 x28/t3   0000000000000000 x29/t4   0000000000000000 x30/t5   0000000000000000 x31/t6   0000000000000000
 ...
```

For a missing instruction, I only care about the line below `IN`, which shows `00000297 auipc`. For correctness, I need the `pc` value and the snapshot of all 32 registers.[^2] My emulator then outputs its own CPU dump to match the structure of QEMU.

To compare the two CPU dumps, I wrote a small tool called `hunt`: it parses the two outputs, iterates through each instruction and compares every register side by side, returning the first mismatch found or the first missing instruction.[^3]

```console
odin run tool/hunt -- qemu_cpu_dump.txt hellope_cpu_dump.txt
Next missing instruction :: 0x80000004:  ea010113          addi                    sp,sp,-352
```

At this point, I felt abundant optimism that the next steps would merely consist of reading the spec, implementing the instruction, and repeating until I had a working program. However, I was blindsided by a fateful detour: compressed instructions. 

### Compressed Instructions

Half of all RISC-V instructions can be represented in just 16 bits: this is good for reducing the program's binary size, but it throws the hot potato to the person decoding. Following the [Spec for Compressed Instructions](https://docs.riscv.org/reference/isa/v20260120/unpriv/c-st-ext.html), the goal is to decompress any 16-bit instruction and assemble it back into its 32-bit form: it can then pass through our main decoder as a normal instruction.

For example, a compressed `addi` in QEMU's trace, where `1141` has only 16 bits:

```
IN: kmain
0x8000002a:  1141              addi                    sp,sp,-16
```

`addi` is of Type-I, which will need to be assembled in the compressed path, and then parsed in the main decoder. From the RISC-V spec: 

```
add immediate

COMPRESSED FORM:

15     13 12    11             7 6            2 1      0
+--------+--------+-------------+--------------+--------+
| funct3 |imm[5]  |   rd/rs1    |   imm[4:0]   |   op   |
+--------+--------+-------------+--------------+--------+

STANDARD FORM:

31                 20 19     15 14   12 11       7 6        0
+--------------------+---------+-------+----------+----------+
|      imm[11:0]     |   rs1   | funct3|    rd    |  opcode  |
+--------------------+---------+-------+----------+----------+

x[rd] = x[rs1] + sext(immediate)
```

```odin
OPCODE :: enum u32 {
	ADDI = 0x13,
}

I_Funct3 :: enum u32 {
	ADDI = 0x0,
}

TypeI :: struct {
	imm:    u32,
	rs1:    u32,
	funct3: u32,
	rd:     u32,
}

MASK_3BIT :: u32(0x7)
MASK_5BIT :: u32(0x1F)
MASK_7BIT :: u32(0x7F)
MASK_12BIT :: u32(0xFFF)

parse_type_i :: proc(ins: u32) -> TypeI {
	return TypeI {
		rd     = (ins >> 7) & MASK_5BIT,
		funct3 = (ins >> 12) & MASK_3BIT,
		rs1    = (ins >> 15) & MASK_5BIT,
		imm    = (ins >> 20) & MASK_12BIT,
	}
}

assemble_type_i :: proc(imm, rs1, rd: u32, op: OPCODE, funct3: I_Funct3) -> u32 {
	return(
		((imm & MASK_12BIT) << 20) |
		((rs1 & MASK_5BIT) << 15) |
		((u32(funct3) & MASK_3BIT) << 12) |
		((rd & MASK_5BIT) << 7) |
		(u32(op) & MASK_7BIT) \
	)
}
```

```odin
QUADRANT :: enum u16 {
	Q0 = 0x0,
	Q1 = 0x1,
	Q2 = 0x2,
}

Q1_INS :: enum u16 {
	ADDI     = 0x0,
}

BITS_1 :: u16(0x1)
BITS_5 :: u16(0x1F)

decompress_16_bit :: proc(ins: u16) -> u32 {
	op := QUADRANT(ins & 0x3)
	funct3 := ins >> 13

	switch op {
	  case .Q0:
	  case .Q1:
        switch Q1_INS(funct3) {
            case .ADDI:
			    // imm = ins[12]<<5 | ins[6:2]
			    rd := u32((ins >> 7) & BITS_5)
			    imm := u32((ins >> 12) & BITS_1) << 5 | u32((ins >> 2) & BITS_5)
			    imm_32 := u32(sign_extend(u32(imm), 6))
			    return assemble_type_i(imm_32, rd, rd, .ADDI, .ADDI)
        }
	  case .Q2:
	}
    return 0
}
```

### Printing characters

The previous episode outlined that the `UART` address is used for getting characters on the screen. Here we encounter that address within the `sb` instruction: [^4]

```odin
case .SB:
	address := cpu.registers[rs1] + u64(imm)
	value := u8(cpu.registers[rs2])

	switch address {
	case UART:
		fmt.printf("%c", value)
	case SYSCON:
		// return POWER_OFF action
	case:
		// Write to memory as the default case, which is just our own []byte of RAM
		ram[address - RAM_OFFSET] = value
	}
```

### Bringing it all together

```odin
ACTION :: enum {
	SEEK,
	JUMP, // some instructions update the program counter, skipping the normal increment.
	POWER_OFF,
}

main :: proc() {
    //...
	for {
		idx := cpu.pc - RAM_OFFSET
		ins := read(ram, i32(idx), u32)
		seek := u64(4)

		if !is_32_bit(ins) {
			ins = decompress_16_bit(u16(ins))
			seek = 2
		}
		decoded, action := decode(ins, &cpu)

		switch action {
			case .SEEK:
				cpu.pc += seek
			case .JUMP:
			case .POWER_OFF:
				return
		}
	}
}

// the lowest 2 bits tell us whether an instruction is compressed.
is_32_bit :: proc(ins: u32) -> bool {
	return ins & 0x3 == 0x3
}
```

After getting more familiar with parsing different formats, and using `hunt` to drive momentum forward... I had arrived at my first program that runs without an operating system:

```
odin run .
Hellope!
```

Episode 3 will introduce the `glassheap` visualiser, to give myself and any poor readers some life :)

[^1]: Previously every code snippet compiled into one program, but I've reduced it to core concepts as the complexity has grown.
[^2]: The snapshot occurs **before** the instruction is executed.
[^3]: QEMU has startup instructions which `hunt` skips. 
[^4]: Likewise, SYSCON is received within the `sw` instruction.
