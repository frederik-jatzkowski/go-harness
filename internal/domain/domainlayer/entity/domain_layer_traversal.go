package domainlayerentity

import "iter"

func walkSlices(slices []DomainSlice) iter.Seq[DomainSlice] {
	return func(yield func(DomainSlice) bool) {
		for _, slice := range slices {
			if !yield(slice) {
				return
			}
			for child := range walkSlices(slice.Children()) {
				if !yield(child) {
					return
				}
			}
		}
	}
}
func (d DomainLayer) AllSlices() iter.Seq[DomainSlice] { return walkSlices(d.Slices()) }
func (d DomainLayer) Services() []Service {
	var result []Service
	for slice := range walkSlices(d.Slices()) {
		if item := slice.Service(); item != nil {
			result = append(result, *item)
		}
	}
	return result
}
func (d DomainLayer) Entities() []Entity {
	var result []Entity
	for slice := range walkSlices(d.Slices()) {
		result = append(result, slice.Entities()...)
	}
	return result
}
func (d DomainLayer) Values() []Value {
	var result []Value
	for slice := range walkSlices(d.Slices()) {
		result = append(result, slice.Values()...)
	}
	return result
}
func (d DomainLayer) Repositories() []Repository {
	var result []Repository
	for slice := range walkSlices(d.Slices()) {
		result = append(result, slice.Repositories()...)
	}
	return result
}
