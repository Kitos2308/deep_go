package main

import (
	"math"
	"testing"
	"unsafe"

	"github.com/stretchr/testify/assert"
)

type Option func(*GamePerson)

const (
	BuilderGamePersonType = iota
	BlacksmithGamePersonType
	WarriorGamePersonType
)

type GamePerson struct {
	x, y, z int32
	gold    uint32

	vitals [3]byte // mana и health по 10 бит
	stats  [2]byte // четыре характеристики по 4 бита
	flags  uint8   // тип: биты 0–1; дом, оружие, семья: биты 2–4
	name   [42]byte
}

func WithName(s string) Option {
	return func(p *GamePerson) {
		if len(s) > len(p.name) {
			panic("имя длиннее 42 байт")
		}
		copy(p.name[:], s)
	}
}

func WithCoordinates(x, y, z int32) Option {
	return func(p *GamePerson) { p.x, p.y, p.z = x, y, z }
}
func WithGold(v uint32) Option {
	return func(p *GamePerson) { p.gold = v }
}

func (p *GamePerson) setVitals(mana, health uint16) {
	if mana > 1000 || health > 1000 {
		panic("mana и health должны быть в диапазоне 0…1000")
	}
	v := uint32(mana) | uint32(health)<<10
	p.vitals = [3]byte{byte(v), byte(v >> 8), byte(v >> 16)}
}

func (p *GamePerson) getVitals() (uint16, uint16) {
	v := uint32(p.vitals[0]) | uint32(p.vitals[1])<<8 | uint32(p.vitals[2])<<16
	return uint16(v & 0x3ff), uint16((v >> 10) & 0x3ff)
}

func WithMana(v uint16) Option {
	return func(p *GamePerson) {
		_, h := p.getVitals()
		p.setVitals(v, h)
	}
}
func WithHealth(v uint16) Option {
	return func(p *GamePerson) {
		m, _ := p.getVitals()
		p.setVitals(m, v)
	}
}

func (p *GamePerson) setStat(i uint, v uint8) {
	if v > 10 {
		panic("характеристика должна быть в диапазоне 0…10")
	}
	n := uint16(p.stats[0]) | uint16(p.stats[1])<<8
	shift := i * 4
	n = n&^(0xf<<shift) | uint16(v)<<shift
	p.stats = [2]byte{byte(n), byte(n >> 8)}
}

func (p *GamePerson) stat(i uint) uint8 {
	n := uint16(p.stats[0]) | uint16(p.stats[1])<<8
	return uint8(n >> (i * 4) & 0xf)
}

func WithRespect(v uint8) Option    { return func(p *GamePerson) { p.setStat(0, v) } }
func WithStrength(v uint8) Option   { return func(p *GamePerson) { p.setStat(1, v) } }
func WithExperience(v uint8) Option { return func(p *GamePerson) { p.setStat(2, v) } }
func WithLevel(v uint8) Option      { return func(p *GamePerson) { p.setStat(3, v) } }

const (
	typeMask  uint8 = 0b00000011
	houseBit  uint8 = 1 << 2
	gunBit    uint8 = 1 << 3
	familyBit uint8 = 1 << 4
)

func WithType(v uint8) Option {
	return func(p *GamePerson) {
		if v > WarriorGamePersonType {
			panic("неизвестный тип игрока")
		}
		p.flags = p.flags&^typeMask | v
	}
}
func WithHouse() Option  { return func(p *GamePerson) { p.flags |= houseBit } }
func WithGun() Option    { return func(p *GamePerson) { p.flags |= gunBit } }
func WithFamily() Option { return func(p *GamePerson) { p.flags |= familyBit } }

func NewGamePerson(options ...Option) GamePerson {
	var p GamePerson
	for _, option := range options {
		option(&p)
	}
	return p
}

func (p *GamePerson) Name() string {
	n := 0
	for n < len(p.name) && p.name[n] != 0 {
		n++
	}
	return string(p.name[:n])
}

func (p *GamePerson) X() int32          { return p.x }
func (p *GamePerson) Y() int32          { return p.y }
func (p *GamePerson) Z() int32          { return p.z }
func (p *GamePerson) Gold() uint32      { return p.gold }
func (p *GamePerson) Respect() uint8    { return p.stat(0) }
func (p *GamePerson) Strength() uint8   { return p.stat(1) }
func (p *GamePerson) Experience() uint8 { return p.stat(2) }
func (p *GamePerson) Level() uint8      { return p.stat(3) }
func (p *GamePerson) Type() uint8       { return p.flags & typeMask }
func (p *GamePerson) HasHouse() bool    { return p.flags&houseBit != 0 }
func (p *GamePerson) HasGun() bool      { return p.flags&gunBit != 0 }
func (p *GamePerson) HasFamilty() bool  { return p.flags&familyBit != 0 }

func (p *GamePerson) Mana() uint16 {
	m, _ := p.getVitals()
	return m
}
func (p *GamePerson) Health() uint16 {
	_, h := p.getVitals()
	return h
}

func TestGamePerson(t *testing.T) {
	assert.LessOrEqual(t, unsafe.Sizeof(GamePerson{}), uintptr(64))

	const (
		x int32 = math.MinInt32
		y int32 = math.MaxInt32
		z int32 = 0

		name = "aaaaaaaaaaaaa_bbbbbbbbbbbbb_cccccccccccccc"

		personType uint8 = BuilderGamePersonType

		gold       uint32 = math.MaxInt32
		mana       uint16 = 1000
		health     uint16 = 1000
		respect    uint8  = 10
		strength   uint8  = 10
		experience uint8  = 10
		level      uint8  = 10
	)

	options := []Option{
		WithName(name),
		WithCoordinates(x, y, z),
		WithGold(gold),
		WithMana(mana),
		WithHealth(health),
		WithRespect(respect),
		WithStrength(strength),
		WithExperience(experience),
		WithLevel(level),
		WithHouse(),
		WithFamily(),
		WithType(personType),
	}

	person := NewGamePerson(options...)
	assert.Equal(t, name, person.Name())
	assert.Equal(t, x, person.X())
	assert.Equal(t, y, person.Y())
	assert.Equal(t, z, person.Z())
	assert.Equal(t, gold, person.Gold())
	assert.Equal(t, mana, person.Mana())
	assert.Equal(t, health, person.Health())
	assert.Equal(t, respect, person.Respect())
	assert.Equal(t, strength, person.Strength())
	assert.Equal(t, experience, person.Experience())
	assert.Equal(t, level, person.Level())
	assert.True(t, person.HasHouse())
	assert.True(t, person.HasFamilty())
	assert.False(t, person.HasGun())
	assert.Equal(t, personType, person.Type())
}
