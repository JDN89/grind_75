package grind

import (
	"math"
)

// Definition for a binary tree node.
type treeNode struct {
	Val   int
	Left  *TreeNode
	Right *TreeNode
}

/*
			1
		   /	     \
		2	     2
	     /     \
	  3	    3
       /    \
      4      4


      STACK OVERVIEW
      PUSH dfs(1)
      	PUSH dfs(LEFT 2)  ->  1.left returns ( true,3)
      	  PUSH dfs(LEFT3)  ->  2.left   (true,2) 		IMPORTANT
      	    PUSH dfs(left 4)  ->  3.left returns (true,1)
      	     PUS dfs (left nil) ->  (true. 0) POP dfs(nil)
      	     PUS dfs (right nil) ->  (true. 0) POP dfs(nil)
      	    POP dfs(left 4)  ->  (true,1)

      	    PUSH dfs(right 4)  ->  3.left returns (true,1)
      	     PUS dfs (left nil) ->  (true. 0) POP dfs(nil)
      	     PUS dfs (right nil) ->  (true. 0) POP dfs(nil)
      	    POP dfs(right 4)  ->  (true,1)

      	  POP dfs(LEFT3)  (false,2)

	  Push dfs(right 3)
    	   Push dfs(nil) -> (true, 0); pop
           Push dfs(nil) -> (true, 0); pop
          Pop dfs(right 3) -> (true, 1)

	  #######################
      	POP dfs(LEFT 2)  ->  (FASLE,3)  IMPORTANT !!!!

	PUSH dfs(RIGHT 2) ->
    	   Push dfs(nil) -> (true, 0); pop
           Push dfs(nil) -> (true, 0); pop
	POP dfs (RIGHT 2) -> (true,1)   IMPORTANT!!!!!

	POP dfs(1)   (FASLE,4)

      3 - 1  <= 1 -> BALANCED is FALSE

      root node will have  (false, 3-1 +1)



*/

// psuedo code
// returns (balanced, height)
// dfs (root) (bool,int) {
//
// 	if root is nill
// 		return  (true,0)
//
// 	left,right isBalanced(root.left) isBalanced(root.right)
//
// 	balanced left[0] == true right [0] == true && abs(left.height - right.height) <=1
//
// 	return (balanced, max(left.height, right.height) +1)
// }
// dfs(root)
//
//
// }

func checkIsBalanced(root *treeNode) (bool, int) {
	if root == nil {
		return true, 0
	}
	leftBalanced, leftHeight := checkIsBalanced((*treeNode)(root.Left))
	rightBalanced, rightHeight := checkIsBalanced((*treeNode)(root.Right))

	balanced := (leftBalanced && rightBalanced && math.Abs(float64(leftHeight)-float64(rightHeight)) <= 1)
	height := math.Max(float64(leftHeight), float64(rightHeight)) + 1
	return balanced, int(height)
}

func isBalanced(root *treeNode) bool {
	balanced, _ := checkIsBalanced(root)
	return balanced
}
