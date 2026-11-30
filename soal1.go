package main

import "fmt"

func main() {
		var n,hari,total,commit,streak,maxstreak int
		
		streak=0
		maxstreak=0
		total=0
		fmt.Scan(&n)
		
		for hari = 0; hari < n; hari++ {
			fmt.Scan(&commit)
			total+=commit
			
			if commit > 0 {
					streak++ 
					
					if streak > maxstreak{
						maxstreak = streak
					}
			}else{ 
				streak = 0
			}
		}
		
		fmt.Println(total,maxstreak)
}