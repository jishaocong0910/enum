// Copyright 2024-present jishaocong0910
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package enum

import (
	"reflect"
	"slices"
	"strings"
	"unsafe"
)

// Val is the base type embedded in each enum value.
// NewType initializes its name and ID from the declaring field.
type Val struct {
	// ID identifies the enum value by package path, value type name, and field name.
	ID string
	// Name is the field name used to declare the enum value.
	Name string
}

func (v Val) enumValue() {}

func (v Val) id() string {
	return v.ID
}

func (v Val) name() string {
	return v.Name
}

// String returns Name, or "<undefined>" if Name is empty.
func (v Val) String() string {
	if v.Name == "" {
		return "<undefined>"
	}
	return v.Name
}

// Is reports whether any target is an enum value with the same ID.
// Nil pointers and targets that are not enum values are ignored.
func (v Val) Is(targets ...any) bool {
	for _, t := range targets {
		if e, ok := t.(enumValue); ok {
			if rv := reflect.ValueOf(e); rv.Kind() == reflect.Pointer && rv.IsNil() {
				continue
			}
			if v.ID == e.id() {
				return true
			}
		}
	}
	return false
}

// Not reports whether none of the targets match the value according to Is.
func (v Val) Not(targets ...any) bool {
	return !v.Is(targets...)
}

// IsUndefined reports whether ID is empty, as it is for a zero value.
func (v Val) IsUndefined() bool {
	return v.ID == ""
}

// IsPresent reports whether ID is nonempty.
func (v Val) IsPresent() bool {
	return !v.IsUndefined()
}

// Typ provides access to the values of an enum type and lookup by name.
// Embed Typ[V] in a struct with fields of type V, then initialize it with NewType.
type Typ[V enumValue] struct {
	values            []V
	names             []string
	nameMap           map[string]V
	nameIgnoreCaseMap map[string]V
	// UNDEFINED is the zero value of V, representing an undefined enum value.
	UNDEFINED V
}

func (t Typ[V]) enumValue(V) {}

// Values returns the declared enum values in declaration order, excluding UNDEFINED.
func (t Typ[V]) Values() []V {
	return slices.Clone(t.values)
}

// Names returns the declared enum value names in declaration order.
func (t Typ[V]) Names() []string {
	return slices.Clone(t.names)
}

// OfName returns the enum value with the given name, or the zero value of V if absent.
func (t Typ[V]) OfName(name string) (v V) {
	if value, ok := t.nameMap[name]; ok {
		v = value
	}
	return
}

// OfNameIgnoreCase returns the enum value with the given name, or the zero value of V if absent.
// It matches names after converting them to lowercase. If multiple names match,
// it returns the first enum value in declaration order.
func (t Typ[V]) OfNameIgnoreCase(name string) (v V) {
	if value, ok := t.nameIgnoreCaseMap[strings.ToLower(name)]; ok {
		v = value
	}
	return
}

// NewType initializes and returns an enum type, assigning names and IDs to its values.
// T must be a struct embedding Typ[V], and V must be a struct embedding Val.
// Fields of type V declare enum values and may be exported or unexported.
// Custom fields on those values are preserved.
func NewType[T enumType[V], V enumValue](t T) T {
	tValue := reflect.ValueOf(&t).Elem()
	values := initEmbedVals[V](tValue)
	initEmbedTyp(tValue, values)
	return tValue.Interface().(T)
}

type enumValue interface {
	enumValue()
	id() string
	name() string
}

type enumType[V enumValue] interface {
	enumValue(V)
}

func initEmbedVals[V enumValue](tValue reflect.Value) []V {
	tType := tValue.Type()
	vType := reflect.TypeFor[V]()
	vTypeName := vType.PkgPath() + "." + vType.Name()
	values := make([]V, 0, tValue.NumField()-1)
	for i := 0; i < tValue.NumField(); i++ {
		field := tType.Field(i)
		if !field.Type.AssignableTo(vType) {
			continue
		}

		fieldValue := tValue.Field(i)
		embedVal := fieldValue.FieldByName("Val")
		val := Val{ID: vTypeName + "." + field.Name, Name: field.Name}

		var v V
		if field.IsExported() {
			embedVal.Set(reflect.ValueOf(val))
			v = fieldValue.Interface().(V)
		} else {
			reflect.NewAt(embedVal.Type(), unsafe.Pointer(embedVal.UnsafeAddr())).Elem().Set(reflect.ValueOf(val))
			v = *(*V)(unsafe.Pointer(fieldValue.UnsafeAddr()))
		}
		values = append(values, v)
	}
	return values
}

func initEmbedTyp[V enumValue](tValue reflect.Value, values []V) {
	names := make([]string, 0, len(values))
	nameMap := make(map[string]V, len(values))
	nameIgnoreCaseMap := make(map[string]V, len(values))
	for _, v := range values {
		names = append(names, v.name())
		nameMap[v.name()] = v
		lowerName := strings.ToLower(v.name())
		if _, ok := nameIgnoreCaseMap[lowerName]; !ok {
			nameIgnoreCaseMap[lowerName] = v
		}
	}
	tValue.FieldByName("Typ").Set(reflect.ValueOf(Typ[V]{
		values:            values,
		names:             names,
		nameMap:           nameMap,
		nameIgnoreCaseMap: nameIgnoreCaseMap,
	}))
}
