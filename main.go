/***************************************
Extreme Points
Author: Bryan Saucedo-Mondragon
Date Completed: 12/5/2024
Description: Create a program, that read/closes a file, while doing so, scan each line, and then display the coordinates back.
***************************************/

package main

import (
  "bufio"
  "fmt"
  "os"
  "strconv"
  "strings"
)

type Point struct {
  X, Y int
}

func NewPoint(x int, y int) Point {
  return Point{X: x, Y: y}
}

func (p Point) GetX() int {
  return p.X
}

func (p Point) GetY() int {
  return p.Y
}

func GetPoints() []Point {
  readFile, err := os.Open("points.txt")
  if err != nil {
    fmt.Println(err)
  }
  defer readFile.Close()
  scanner := bufio.NewScanner(readFile)

  var points []Point

  for scanner.Scan() {
    line := scanner.Text()
    coordinates := strings.Split(line, ",")
    x, _ := strconv.Atoi(coordinates[0])
    y, _ := strconv.Atoi(coordinates[1])
    points = append(points, NewPoint(x, y))
  }

  if err := scanner.Err(); err != nil {
    return nil
  }

  return points
}

func findMinMaxPoints(points []Point) (Point, Point, Point, Point) {
  minXPoint, maxXPoint := points[0], points[0]
  minYPoint, maxYPoint := points[0], points[0]

  for _, point := range points {
    if point.X < minXPoint.X {
      minXPoint = point
    }
    if point.X > maxXPoint.X {
      maxXPoint = point
    }
    if point.Y < minYPoint.Y {
      minYPoint = point
    }
    if point.Y > maxYPoint.Y {
      maxYPoint = point
    }
  }

  return minXPoint, maxXPoint, minYPoint, maxYPoint
}

func main() {
  coordinatePoints := GetPoints()

  if coordinatePoints == nil {
    fmt.Println("Error reading coordinate points.")
    return
  }

  fmt.Printf("%d coordinate points found:\n\n", len(coordinatePoints))
  for _, point := range coordinatePoints {
    fmt.Printf("(%d, %d)\n", point.GetX(), point.GetY())
  }

  minX, maxX, minY, maxY := findMinMaxPoints(coordinatePoints)
  fmt.Printf("\nMinimum X Coordinate Point: (%d, %d)\n", minX.GetX(), minX.GetY())
  fmt.Printf("Maximum X Coordinate Point: (%d, %d)\n", maxX.GetX(), maxX.GetY())
  fmt.Printf("Minimum Y Coordinate Point: (%d, %d)\n", minY.GetX(), minY.GetY())
  fmt.Printf("Maximum Y Coordinate Point: (%d, %d)\n", maxY.GetX(), maxY.GetY())
}
