package main

import "fmt"

func main() {
	// declaration
	// var myMap map[string]string // map[key]value

	// myMap["key1"] = "value1"
	// Map is by default pass by reference, means that require memory to write
	// over the map similar to pointer
	// hence the above assignment will fail
	// To initialize map 2 ways 1. make 2. using {}
	// Make: This assigns the memory to the myMap and you can access that and the map
	// become not nil

	// myMap = make(map[string]string)
	// if myMap != nil {
	// 	myMap["key1"] = "sample value"
	// }
	// fmt.Println(myMap)
	// fmt.Printf("Map for key1 the value is %q\n", myMap["key1"])

	// Using {} where you can provide key value pair inline or later but the
	// memory addresss is created
	// You can now assign value to the same.
	// sampleMap := map[string]string{}
	// fmt.Printf("sample map: %q\n", sampleMap)
	// sampleMap["testkey"] = "testvalue"
	// fmt.Printf("sample map: %q\n", sampleMap)

	// below is the address or pointer of the map is created and the value is changed
	// of the sampleMap2 if the PrintMap changed the value of testkey
	// sampleMap2 := &map[string]string{}
	// fmt.Printf("sample map: %q\n", sampleMap2)
	// (*sampleMap2)["testkey"] = "testvalue"
	// fmt.Printf("sample map: %q\n", *sampleMap2)
	// PrintMap(*sampleMap2)
	// fmt.Printf("sample map: %q\n", *sampleMap2)

	// Below we have created a map without pointer variable
	// still the value is changed from the PrintMap function
	// That means the maps are call by reference by default
	sampleMap3 := map[string]string{}
	fmt.Printf("sample map3 1: %q\n", sampleMap3)
	sampleMap3["testkey"] = "testvalue"
	fmt.Printf("sample map3 2: %q\n", sampleMap3)
	PrintMap(sampleMap3)
	fmt.Printf("sample map3 3: %q\n", sampleMap3)

	// check if the value is present in the key
	value, ok := sampleMap3["testkey"]
	if ok {
		fmt.Printf("value for map3 is %q\n", value)
	} else {
		fmt.Printf("value for map3 is not present\n")
	}
	// value for testkey2 is not present
	value, ok = sampleMap3["testkey2"]
	if ok {
		fmt.Printf("value for map3 is %q\n", value)
	} else {
		fmt.Printf("value for map3 is not present\n")
	}
	// delete key from map

	delete(sampleMap3, "testkey")
	value, ok = sampleMap3["testkey"]
	if ok {
		fmt.Printf("value for map3 is %q\n", value)
	} else {
		fmt.Printf("value for map3 is not present\n")
	}
	for i := range 5 {
		sampleMap3[fmt.Sprint(i)] = fmt.Sprint(i)
	}
	// iterate over the map
	for key, value := range sampleMap3 {
		fmt.Printf("key: %q, value: %q\n", key, value)
	}
}

func PrintMap(myMap map[string]string) {
	myMap["testkey"] = "new value"
	fmt.Printf("value for map3 is %q\n", myMap["testkey"])
}
