package arrays

func Sum(numbers []int)(sum int){
	
	for _,num := range numbers{
      sum += num
	}
	return
}


func SumAll(numbersToSum ...[]int) []int {
	lengthOfNumbers := len(numbersToSum)
	sums := make([]int, lengthOfNumbers)

	for i, numbers := range numbersToSum {
		sums[i] = Sum(numbers)
	}
	return sums
}

func SumAllTails(numbersToSum ...[]int)[]int{
	var sums []int 
	for _,numbers := range numbersToSum {
		if len(numbers) == 0 {
			sums = append(sums, 0)
			continue
		}
		numbers = numbers[1:]
        sum := Sum(numbers)
		sums = append(sums, sum)
	}
	return sums
}

