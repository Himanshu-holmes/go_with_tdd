package shapes

import (
	"math"
	"testing"
)



func TestPerimeter(t *testing.T) {
	t.Run("rectangle",func(t *testing.T) {

		rectangle := Rectangle{
			Height: 10.0,
			Width: 10.0,
		}
	  got:= rectangle.Perimeter()
	  want := 40.0
	 checkMeasurements(t,got,want)
	})

	t.Run("circle",func(t *testing.T) {
		circle := Circle{Radius: 10.0}
		got := math.Round(circle.Perimeter()*100)/100
		want := 62.83
		checkMeasurements(t,got,want)
	})
}

func TestArea(t *testing.T){
	areaTest := []struct{
		name  string
		shape Shape
		hasArea float64
	}{
		{name: "rectangle",shape:Rectangle{12, 6},hasArea: 72.00},
		{name:"circle",shape:Circle{10}, hasArea: 314.1592653589793},
		{name:"triangle",shape:Triangle{12.0, 6.0},hasArea: 36.00},
	}

	for _,tt := range areaTest {
		t.Run(tt.name,func(t *testing.T) {
			got := tt.shape.Area()
			if got != tt.hasArea {
				t.Errorf("%#v got %g want %g",tt.shape,got,tt.hasArea)
			}

		})
		
	}

}


func checkMeasurements(t testing.TB, got, want float64) {
	t.Helper()
	if got != want {
		t.Errorf(" got %.2f want %.2f",got, want)
	}
}