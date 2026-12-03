// L3-17 多时区时钟墙
package exercise

type Tick struct{ Zone, Time string }

func Wall(clocks map[string]<-chan string) <-chan Tick {
	panic("TODO: Wall")
}
