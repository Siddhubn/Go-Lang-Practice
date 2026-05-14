package main

import (
	"bufio"
	"fmt"
	"math"
	"os"
	"strconv"
	"strings"
)

var onlyName string = "Siddharth"

func sayGreeting(name string) {
	fmt.Printf("Good morning %v \n", name)
}
func sayBye(name string) {
	fmt.Printf("GoodBye %v \n", name)
}
func cycleNames(names []string, cycle func(string)) {
	for _, name := range names {
		cycle(name)
	}
}
func circleArea(r float64) float64 {
	return math.Pi * r * r
}

func getInitials(name string) (string, string) {
	cap := strings.ToUpper(name)
	parts := strings.Split(cap, " ")
	initials := []string{}
	for _, part := range parts {
		initials = append(initials, part[:1])
	}
	if len(initials) > 1 {
		return initials[0], initials[1]
	}
	return initials[0], "_"
}

func updateName(name *string) {
	*name = "howser"
}

func updateMenu(m map[string]float64) {
	m["pie"] = 669
}

var Score int = 99

func getInput(prompt string, r *bufio.Reader) (string, error) {
	fmt.Print(prompt)
	input, err := r.ReadString('\n')
	return strings.TrimSpace(input), err
}

func createBill() bill {
	reader := bufio.NewReader(os.Stdin)
	name, _ := getInput("Enter the name of the bill: ", reader)
	b := newBill(name)
	fmt.Println("Created the bill - ", b.name)
	return b
}

func promptOptions(b bill) {
	reader := bufio.NewReader(os.Stdin)
	opt, _ := getInput("choose an option (a-add item, s-save file, t-add tip): ", reader)
	switch opt {
	case "a":
		item, _ := getInput("Item name: ", reader)
		price, _ := getInput("Item Price: ", reader)
		p, err := strconv.ParseFloat(price, 64)
		if err != nil {
			fmt.Println("The price is not a number")
			promptOptions(b)
		}
		b.addItem(item, p)
		fmt.Println("Item added - ", item, price)
		promptOptions(b)
	case "s":
		b.save()
		fmt.Println("file saved successfully")
	case "t":
		tip, _ := getInput("Enter tip amount($): ", reader)
		fmt.Println(tip)
		t, err := strconv.ParseFloat(tip, 64)
		if err != nil {
			fmt.Println("the tip amount is not a number")
			promptOptions(b)
		}
		b.updateTip(t)
		fmt.Println("tip added - ", tip)
		promptOptions(b)
	default:
		fmt.Println("choose a valid option")
		promptOptions(b)
	}
}

func main() {
	/*
		var nameOne string = "John"
		var nameTwo = "Doe"
		fmt.Println(nameOne, nameTwo)
		fmt.Println()

		nameOne = "Tony"
		nameTwo = "Stark"
		var nameThree string
		fmt.Println(nameOne, nameTwo, nameThree)

		nameFour := "Mjolnir" //show hand operator
		fmt.Println(nameFour)

		fmt.Println(onlyName)
	*/
	/*
		var ageOne int = 22
		var ageTwo = 25
		ageThree := 30
		fmt.Println(ageOne, ageTwo, ageThree)

		var numOne int8 = 127
		fmt.Println(numOne)
		var numTwo int64 = 6546446456
		fmt.Println(numTwo)

		var numThree uint8 = 255
		fmt.Println(numThree)

		var floatOne float32 = 3.14
		var floatTwo float64 = 3.141592653589793238462643383279502884197169399375105820974944592307816406286208998628034825342117067982148086513282306647093844609550582231725359408128481117450284102701938521105559644622948954930381964428810975665933446128475648233786783165271201909145648566923460348610454326648213393607260249141273724587006606315588174881520920962829254091715364367892590360011330530548820466521384146951941511609433057270365759591953092186117381932611793105118548074462379962749567351885752724891227938183011949129833673362440656643086021394946395224737190702179860943702770539217176293176752384674818467669405132000568127145263560827785771342757789609173637178721468440901224953430146549585371050792279689258923542019956112129021960864034418159813629774771309960518707211349999998372978049951059731732816096318595024459455346908302642522308253344685035261931188171010003137838752886587533208381420617177669147303598253490428755468731159562863882353787593751957781857780532171226806613001927876611195909216420198938095257201065485863278865936153381827968230301952035301852968995773622599413891249721775283479131515574857242454150695950829533116861727855889075098381754637464939319255060400927701671139009848824012858361603563707660104710181942955596198946767837449448255379774726847104047534646208046684259069491293313677028989152104752162056966024058038150193511253382430035587640247496473263914199272604269922796782354781636009341721641219924586315030286182974555706749838505494588586
		fmt.Println(floatOne, floatTwo)
	*/
	/*
		fmt.Println() // ends with \n automatically
		//all of the methods accessing from a package, first letter must be capital
		fmt.Print() // doesnt move to the next line at the end,
		// we can manually move to the next line using \n
		age := 65
		name := "Siddharth"
		fmt.Println("my age is", age, "and my name is", name) //variable embedded string
		// Formatted String [Printf, %_ = format specifier]
		fmt.Printf("my age is %v and name is %v \n", age, name)
		// the %v[format specifiers] is replaced by the arguments passed, order sensitive
		// format specifiers: %v - default format for variable
		// %q - used to represent the variable's[arguments] value as quotes in console
		// %q only works on strings, doesn't work for age as it is int
		// displays "#" if %q is used on a int variable
		fmt.Printf("my age is %v and name is %q \n", age, name)
		// %t - used to know the type of the variable
		fmt.Printf("age is of type %t \n", age)
		// %f - used to format a float value
		fmt.Printf("you scored %f points! \n", 255.55) //value can be directly passed here
		// can limit the number of decimals and round off being shown after . by using %0.nf
		// n replaced by the number of places to be shown
		fmt.Printf("you scored %0.2f points! \n", 245.555)
		// Sprintf (Save formatting strings) - allows to store a formatted string into a var
		var str = fmt.Sprintf("the age is %v and the name is %v", age, name)
		fmt.Println("the saved string is: ", str)
	*/

	/*
		// var variable name [size]datatype = [size]datatype{value1,..}-syntax for define array
		var ages [3]int = [3]int{20, 25, 28} //fixed length, need to mention values in {}
		var agesTwo = [3]int{20, 25, 38}
		// its okay even if the datatype is not defined but the format must be proper
		// can print the array by variable, can print the size of the array using len(ages)
		fmt.Println(ages, len(ages))
		fmt.Println(ages, len(agesTwo))
		names := [4]string{"yoshi", "mario", "peach", "bowser"} //showhand opearator
		fmt.Println(names, len(names))

		// slices (use arrays under the hood)
		var scores = []int{100, 50, 60} //is a slice not an array which has a fixed length
		// can change one of these values
		names[1] = "luigi"
		scores[2] = 25
		// can append items to a slice but not an array
		scores = append(scores, 90) // doesnt actually change the scores variable, it returns a new slice
		// in order to append the array with the values we need to add it to the variable by
		scores = append(scores, 85) // its like overwriting the variable with new slice
		fmt.Println(scores, len(scores))
		// Slice Ranges
		rangeOne := names[1:3]
		rangeTwo := names[2:]
		rangeThree := names[:3]
		fmt.Println(rangeOne, rangeTwo, rangeThree)
		rangeOne = append(rangeOne, "koopa")
		fmt.Println(rangeOne)
	*/

	/*
		greeting := "hello there friends!"
		fmt.Println(strings.Contains(greeting, "hello"))         //returns true if present in the value
		fmt.Println(strings.ReplaceAll(greeting, "hello", "hi")) // doesnt actually alter the str
		//replaceAll doesnt alter the string, it just returns a new copy with correction
		fmt.Println(strings.ToUpper(greeting))     // all chars to uppercase
		fmt.Println(strings.Index(greeting, "ll")) // returns the position
		fmt.Println(strings.Split(greeting, " "))  // return the response as an array of sep

		ages := []int{45, 20, 35, 30, 75, 60, 50, 25}
		sort.Ints(ages) //package and method to sort an array of integers, argument - slice
		// Sort packages Ints method makes changes to the original array
		index := sort.SearchInts(ages, 30) //returns the position inside the ages after sort
		fmt.Println(index)                 // if the passed number not present returns last position
		// sort with strings
		names := []string{"yoshi", "mario", "peach", "howser", "luigi"}
		sort.Strings(names) //directly sorts the original array
		fmt.Println(names)
		fmt.Println(sort.SearchStrings(names, "howser"))
	*/

	/*
		x := 0
		for x < 5 { // works like a while loop in this case
			fmt.Println("Value of x is: ", x)
			x++
		}
		for i := 0; i < 5; i++ { // works like a regular for loop
			fmt.Println("Value of i is: ", i)
		}
		names := []string{"maria", "peach", "howser"}
		for i := 0; i < len(names); i++ {
			fmt.Println("Value of i is", names[i])
		}
		for index, value := range names { // works like a for in loop
			fmt.Printf("the value at index %v is %v \n", index, value)
		}
		for _, value := range names { //index not used so it will show error, replace it
			// with _
			fmt.Printf("the value is %v \n", value) // _ can be used when defined and
			//currently not used
		}
		for _, value := range names { //index not used so it will show error, replace it
			// with _
			fmt.Printf("the value is %v \n", value) // _ can be used when defined and                                                // currently not used
			value = "new string"                    // value will not be changed in the slice
		}*/
	/*
		age := 45
		fmt.Println(age <= 50) //true
		fmt.Println(age >= 50) //false
		fmt.Println(age == 45) //true
		fmt.Println(age != 50) //true
		if age < 30 {
			fmt.Println("age is less than 30")
		} else if age < 40 {
			fmt.Println("age is less than 40")
		} else {
			fmt.Println("age is not less than 45")
		}
		names := []string{"mario", "luigi", "yoshi", "peach", "howser"}
		for index, value := range names {
			if index == 1 {
				fmt.Printf("continuing at pos %v \n", index)
				continue // break out of current iteration and continue with the loop
			}
			if index > 2 {
				fmt.Printf("breaking at pos %v \n", index)
				break
			}
			fmt.Printf("the value at pos %v is %v \n", index, value)
		}
	*/
	/*
		sayGreeting("mario")
		sayGreeting("luigi")
		sayBye("peach")
		cycleNames([]string{"maria", "peach", "luigi"}, sayGreeting)
		cycleNames([]string{"maria", "peach", "luigi"}, sayBye)
		a1 := circleArea(10.5)
		a2 := circleArea(22.7)
		fmt.Printf("area of circle: %0.2f", a1)
		fmt.Printf("area of circle: %0.2f", a2)
	*/
	/*
		initialOne, initialTwo := getInitials("tony stark")
		initialThree, initialFour := getInitials("captain")
		fmt.Printf("initials are %v and %v \n", initialOne, initialTwo)
		fmt.Printf("initials are %v and %v \n", initialThree, initialFour)
	*/

	/*
		sayHello("Siddharth")
		for _, v := range Points {
			fmt.Println(v)
		}
		sayScore()
	*/

	/*
		menu := map[string]float64{
			"soup":    499,
			"salad":   799,
			"pie":     299,
			"noodles": 899, // comma mustbe added afterthelast key-value pair in a map
		}
		fmt.Println(menu)        // prints the output as map[key-value pairs]
		fmt.Println(menu["pie"]) // prints the value of the key specified

		// looping maps
		for k, v := range menu {
			fmt.Println(k, "-", v)
		}

		// ints as key type
		phonebook := map[int]string{
			5549484884: "mario",
			6544846684: "peach",
			4646465564: "luigi",
		}
		fmt.Println(phonebook)
		fmt.Println(phonebook[5549484884])
		for k, v := range phonebook {
			fmt.Println(k, "-", v)
		}
		// updating an item in the map
		phonebook[6544846684] = "howser" // it has to be a string cause allvalues are strings
		fmt.Println(phonebook)
		phonebook[4646465564] = "yoshi"
		fmt.Println(phonebook)
	*/
	/*
		// group A types: strings, ints, bools, floats, arrays, structs
		name := "tifa"
		updateName(name)
		fmt.Println(name) // output remains unchanged cause we have passed it as value
		// everytime we call a function go creates a copy of the variable
		// computer memory - 0x0001[age] - 35, 0x0002, 0x0003
		// age acts as the label for the computer memory
		name = updateName(name) //this will update the variable with the new value
		fmt.Println(name)       // thats the value values are passed thru group A
		// group B types -> slices, maps, functions
		menu := map[string]float64{
			"pie":       595,
			"ice cream": 399,
		}
		updateMenu(menu)
		fmt.Println(menu)
	*/

	/*
		name := "tifa"
		//updateName(name)
		//fmt.Println(name)
		// fmt.Println("memory address of name is: ",&name) // reference to the pointer
		m := &name
		//fmt.Println("memory address:",m)
		//fmt.Println("value at memory address:",*m) // dereference to the value
		fmt.Println(name)
		updateName(m)
		fmt.Println(name)
	*/
	/*
		mario_bill := newBill("mario's bill")
		fmt.Println(mario_bill)
	*/
	/*
		mario_bill := newBill("mario's bill")
		fmt.Println(mario_bill.format())
	*/
	/*
		mario_bill := newBill("mario's bill")
		mario_bill.updateTip(10)
		mario_bill.addItem("soup", 120)
		mario_bill.addItem("salad", 100)
		mario_bill.addItem("pie", 80)
		mario_bill.addItem("noodle", 120)
		fmt.Println(mario_bill.format())
	*/
	/*
		mario_bill := createBill()
		fmt.Println(mario_bill.format())
	*/
	/*
		mario_bill := createBill()
		promptOptions(mario_bill)
	*/
	/*
		bill := createBill()
		promptOptions(bill)
	*/
}
