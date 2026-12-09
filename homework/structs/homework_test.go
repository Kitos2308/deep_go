package main

import (
	"math"
	"testing"
	"unsafe"

	"github.com/stretchr/testify/assert"
)

type Option func(*GamePerson)

func WithName(name string) func(*GamePerson) {
	return func(person *GamePerson) {
		person.name = name
	}
}

func WithCoordinates(x, y, z int32) func(*GamePerson) {
	return func(person *GamePerson) {
		person.x = x
		person.y = y
		person.z = z
	}
}

func WithGold(gold uint32) func(*GamePerson) {
	return func(person *GamePerson) {
		person.gold = gold
	}
}

func WithMana(mana uint16) func(*GamePerson) {
	return func(person *GamePerson) {
		person.mana = mana
	}
}

func WithHealth(health uint16) func(*GamePerson) {
	return func(person *GamePerson) {
		person.health = health
	}
}

func WithRespect(respect uint8) func(*GamePerson) {
	return func(person *GamePerson) {
		person.respect = respect
	}
}

func WithStrength(strength uint8) func(*GamePerson) {
	return func(person *GamePerson) {
		person.strength = strength
	}
}

func WithExperience(experience uint8) func(*GamePerson) {
	return func(person *GamePerson) {
		person.experience = experience
	}
}

func WithLevel(level uint8) func(*GamePerson) {
	return func(person *GamePerson) {
		person.level = level
	}
}

func WithHouse() func(*GamePerson) {
	return func(person *GamePerson) {
		person.withHouse = true
	}
}

func WithGun() func(*GamePerson) {
	return func(person *GamePerson) {
		person.withGun = true

	}
}

func WithFamily() func(*GamePerson) {
	return func(person *GamePerson) {
		person.withFamily = true
	}
}

func WithType(personType uint8) func(*GamePerson) {
	return func(person *GamePerson) {
		person.personType = personType
	}
}

const (
	BuilderGamePersonType = iota
	BlacksmithGamePersonType
	WarriorGamePersonType
)

type GamePerson struct {
	name string

	x          int32
	y          int32
	z          int32
	gold       uint32
	mana       uint16
	health     uint16
	respect    uint8
	strength   uint8
	experience uint8
	level      uint8

	personType uint8

	withGun    bool
	withFamily bool
	withHouse  bool
}

func NewGamePerson(options ...Option) GamePerson {
	gamePerson := GamePerson{}
	for _, option := range options {
		option(&gamePerson)

	}
	return gamePerson
}

func (p *GamePerson) Name() string {
	return p.name
}

func (p *GamePerson) X() int32 {
	return p.x
}

func (p *GamePerson) Y() int32 {
	return p.y
}

func (p *GamePerson) Z() int32 {
	return p.z
}

func (p *GamePerson) Gold() uint32 {
	return p.gold
}

func (p *GamePerson) Mana() uint16 {
	return p.mana
}

func (p *GamePerson) Health() uint16 {
	return p.health
}

func (p *GamePerson) Respect() uint8 {
	return p.respect
}

func (p *GamePerson) Strength() uint8 {
	return p.strength
}

func (p *GamePerson) Experience() uint8 {
	return p.experience
}

func (p *GamePerson) Level() uint8 {
	return p.level
}

func (p *GamePerson) HasHouse() bool {
	return p.withHouse
}

func (p *GamePerson) HasGun() bool {
	return p.withGun
}

func (p *GamePerson) HasFamilty() bool {
	return p.withFamily
}

func (p *GamePerson) Type() uint8 {
	return p.personType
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
