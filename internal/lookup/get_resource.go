package lookup

import (
	"fmt"

	h "github.com/andreasSchauer/finalfantasyxapi/internal/general/helpers"
	"github.com/andreasSchauer/finalfantasyxapi/internal/seeding/seedtypes"
)

func GetResourceByID[T seedtypes.LookupableID](id int32, lookup map[int32]T) (T, error) {
	resource, found := lookup[id]
	if !found {
		var zeroType T
		return zeroType, fmt.Errorf("couldn't find %s with id '%d'", h.GetTypeName[T](), id)
	}

	return resource, nil
}

func GetResource[T seedtypes.LookupableKey, K any](key K, lookup map[string]T) (T, error) {
	switch k := any(key).(type) {
	case string:
		return getResourceByName(k, lookup)
	case seedtypes.LookupableKey:
		return getResourceByKey(k, lookup)
	default:
		var zeroType T
		return zeroType, fmt.Errorf("key must be either string or seedtypes.Lookupable, got %T", key)
	}
}

func getResourceByName[T seedtypes.LookupableKey](key string, lookup map[string]T) (T, error) {
	resource, found := lookup[key]
	if !found {
		var zeroType T
		return zeroType, h.NewErr(key, fmt.Errorf("couldn't find %s '%s'", h.GetTypeName[T](), key))
	}

	return resource, nil
}

func getResourceByKey[T, K seedtypes.LookupableKey](obj K, lookup map[string]T) (T, error) {
	key := seedtypes.Key(obj)

	resource, err := GetResource(key, lookup)
	if err != nil {
		var zeroType T
		return zeroType, h.NewErr(obj.String(), fmt.Errorf("couldn't find %s", h.GetTypeName[T]()))
	}

	return resource, nil
}

func GetResources[T seedtypes.LookupableKey, K any](keys []K, lookup map[string]T) ([]T, error) {
	objects := make([]T, len(keys))

	for i, key := range keys {
		obj, err := GetResource(key, lookup)
		if err != nil {
			return nil, err
		}

		objects[i] = obj
	}

	return objects, nil
}

func IDsToNames[T seedtypes.IsNamed](ids []int32, lookup map[int32]T) ([]string, error) {
	names := make([]string, len(ids))

	for i, id := range ids {
		obj, err := GetResourceByID(id, lookup)
		if err != nil {
			return nil, err
		}

		names[i] = obj.GetResParamsNamed().Name
	}

	return names, nil
}

func TypedRefsToResources[T seedtypes.LookupableKey](refs []seedtypes.AbilityReference, lookup map[string]T) ([]T, error) {
	objects := make([]T, len(refs))

	for i, ref := range refs {
		obj, err := GetResource(ref.Untyped(), lookup)
		if err != nil {
			return nil, err
		}

		objects[i] = obj
	}

	return objects, nil
}
