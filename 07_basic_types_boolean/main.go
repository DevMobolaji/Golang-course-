package main

func main() {
	//BOOLEAN

	isActive := true
	isAdmin := false

	//AND &&
	canOPenDashboard  := isActive && isAdmin
	println("Can Open Dashboard:", canOPenDashboard)

	//OR ||
	canViewContent := isActive || isAdmin
	println("Can View Content:", canViewContent)

	//NOT !
	isNotActive := !isActive
	println("Is Not Active:", isNotActive)
}