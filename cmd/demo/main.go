package main

import (
	"fmt"
	"os"
	"strings"

	"github.com/lib-x/dijkstrabreakthrough-go"
)

func main() {
	// Display program header with breakthrough information
	printHeader()

	// TEST CASE 1: Small graph correctness verification
	fmt.Println("\n🧪 TEST CASE 1: Algorithm Correctness Verification")
	fmt.Println("Purpose: Verify all algorithms produce identical shortest-path results")

	smallGraph, err := dijkstra.NewTestGraph("path", 6)
	if err != nil {
		fmt.Printf("Error creating graph: %v\n", err)
		os.Exit(1)
	}

	dijkstraSmall, err := dijkstra.TraditionalDijkstra(smallGraph, 0)
	if err != nil {
		fmt.Printf("Error running Dijkstra: %v\n", err)
		os.Exit(1)
	}

	breakthroughSmall, err := dijkstra.BreakthroughAlgorithm(smallGraph, 0)
	if err != nil {
		fmt.Printf("Error running Breakthrough: %v\n", err)
		os.Exit(1)
	}

	bellmanSmall, err := dijkstra.BellmanFord(smallGraph, 0)
	if err != nil {
		fmt.Printf("Error running Bellman-Ford: %v\n", err)
		os.Exit(1)
	}

	// Display results for manual inspection
	dijkstraSmall.PrintResults(0)
	breakthroughSmall.PrintResults(0)

	// Verify correctness
	correctnessVerified := dijkstra.VerifyResults(dijkstraSmall, breakthroughSmall, bellmanSmall)

	statusSymbol := "✅"
	statusText := "ALL ALGORITHMS CORRECT"
	if !correctnessVerified {
		statusSymbol = "❌"
		statusText = "DISCREPANCY DETECTED"
	}
	fmt.Printf("\n🎯 Correctness Status: %s %s\n", statusSymbol, statusText)

	// TEST CASE 2: Medium sparse graph performance comparison
	fmt.Println("\n\n⚡ TEST CASE 2: Performance on Medium Sparse Graph")
	fmt.Println("Purpose: Demonstrate breakthrough algorithm advantages on ideal graph type")

	mediumGraph, err := dijkstra.NewTestGraph("sparse", 100)
	if err != nil {
		fmt.Printf("Error creating graph: %v\n", err)
		os.Exit(1)
	}

	dijkstra.AnalyzeComplexity(100, mediumGraph.EdgeCount())

	// Run performance comparison
	fmt.Println("\nExecuting algorithms on medium graph...")

	dijkstraMedium, err := dijkstra.TraditionalDijkstra(mediumGraph, 0)
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		os.Exit(1)
	}

	breakthroughMedium, err := dijkstra.BreakthroughAlgorithm(mediumGraph, 0)
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		os.Exit(1)
	}

	// Display performance comparison
	printPerformanceComparison(dijkstraMedium, breakthroughMedium)

	// TEST CASE 3: Large sparse graph scalability test
	fmt.Println("\n\n🔬 TEST CASE 3: Large Graph Scalability Analysis")
	fmt.Println("Purpose: Demonstrate scalability advantages on larger problem instances")

	largeGraph, err := dijkstra.NewTestGraph("sparse", 1000)
	if err != nil {
		fmt.Printf("Error creating graph: %v\n", err)
		os.Exit(1)
	}

	dijkstra.AnalyzeComplexity(1000, largeGraph.EdgeCount())

	fmt.Println("\nExecuting algorithms on large graph...")

	dijkstraLarge, err := dijkstra.TraditionalDijkstra(largeGraph, 0)
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		os.Exit(1)
	}

	breakthroughLarge, err := dijkstra.BreakthroughAlgorithm(largeGraph, 0)
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		os.Exit(1)
	}

	fmt.Println("\n📈 LARGE GRAPH PERFORMANCE RESULTS:")
	fmt.Println(strings.Repeat("-", 50))
	fmt.Printf("Traditional Dijkstra:     %8.3f ms\n", dijkstraLarge.ExecutionTimeMillis())
	fmt.Printf("Breakthrough Algorithm:   %8.3f ms\n", breakthroughLarge.ExecutionTimeMillis())

	largeGraphSpeedup := dijkstraLarge.ExecutionTimeMillis() / breakthroughLarge.ExecutionTimeMillis()
	fmt.Printf("Scalability speedup:      %8.2fx\n", largeGraphSpeedup)

	// Verify results still match on large graph
	largeGraphCorrect := dijkstra.VerifyResults(dijkstraLarge, breakthroughLarge)
	status := "✅ VERIFIED"
	if !largeGraphCorrect {
		status = "❌ FAILED"
	}
	fmt.Printf("Large graph correctness:  %s\n", status)

	// FINAL SUMMARY
	printSummary()
}

// printHeader prints the program header with breakthrough information.
func printHeader() {
	fmt.Println(strings.Repeat("=", 80))
	fmt.Println("BREAKING THE SORTING BARRIER: REVOLUTIONARY SHORTEST-PATH ALGORITHMS")
	fmt.Println("Demonstrating the First Major Breakthrough Since 1984")
	fmt.Println(strings.Repeat("=", 80))
	fmt.Println("🏆 Winner: STOC 2025 Best Paper Award")
	fmt.Println("📝 Paper: \"Breaking the Sorting Barrier for Directed Single-Source Shortest Paths\"")
	fmt.Println("👥 Authors: Ran Duan, Jiayi Mao, Xiao Mao, Xinkai Shu, Longhui Yin (Tsinghua University)")
	fmt.Println("🔗 ArXiv: https://arxiv.org/abs/2504.17033")
	fmt.Println(strings.Repeat("=", 80))
}

// printPerformanceComparison prints performance comparison results.
func printPerformanceComparison(dijkstra, breakthrough *dijkstra.Result) {
	fmt.Println("\n📊 PERFORMANCE COMPARISON RESULTS:")
	fmt.Println(strings.Repeat("-", 50))
	fmt.Printf("Traditional Dijkstra:     %8.3f ms\n", dijkstra.ExecutionTimeMillis())
	fmt.Printf("Breakthrough Algorithm:   %8.3f ms\n", breakthrough.ExecutionTimeMillis())

	actualSpeedup := dijkstra.ExecutionTimeMillis() / breakthrough.ExecutionTimeMillis()
	fmt.Printf("Measured speedup:         %8.2fx\n", actualSpeedup)

	var performanceAssessment string
	if actualSpeedup > 1.5 {
		performanceAssessment = "🚀 EXCELLENT - Significant performance gain achieved!"
	} else if actualSpeedup > 1.1 {
		performanceAssessment = "✅ GOOD - Notable performance improvement"
	} else if actualSpeedup > 0.9 {
		performanceAssessment = "⚖️ COMPARABLE - Similar performance to traditional approach"
	} else {
		performanceAssessment = "⚠️ SLOWER - Traditional algorithm performed better (implementation overhead)"
	}
	fmt.Println(performanceAssessment)
}

// printSummary prints the final summary.
func printSummary() {
	fmt.Println("\n\n" + strings.Repeat("=", 80))
	fmt.Println("🎊 BREAKTHROUGH ALGORITHM DEMONSTRATION SUMMARY")
	fmt.Println(strings.Repeat("=", 80))

	fmt.Println("🔥 REVOLUTIONARY ACHIEVEMENT:")
	fmt.Println("   • First shortest-path algorithm to break the 41-year sorting barrier")
	fmt.Println("   • Reduces complexity from O(m + n log n) to O(m log^(2/3) n)")
	fmt.Println("   • Fundamental breakthrough in algorithmic theory")

	fmt.Println("\n📈 IMPLEMENTATION NOTE:")
	fmt.Println("   • This is a simplified conceptual implementation")
	fmt.Println("   • Demonstrates key ideas: frontier clustering, batch processing, pruning")
	fmt.Println("   • Full research algorithm requires recursive BMSSP, FindPivots, special data structures")

	fmt.Println("\n🧠 KEY INNOVATIONS:")
	fmt.Println("   • Frontier-based clustering instead of global sorting")
	fmt.Println("   • Hybrid Dijkstra-Bellman-Ford relaxation strategy")
	fmt.Println("   • Batch processing with optimal cluster size log^(2/3) n")
	fmt.Println("   • Partial ordering maintenance for efficiency")

	fmt.Println("\n🌍 REAL-WORLD IMPACT:")
	fmt.Println("   • GPS navigation systems with millions of intersections")
	fmt.Println("   • Internet routing protocols for large-scale networks")
	fmt.Println("   • Supply chain and logistics optimization")
	fmt.Println("   • Scientific computing and network analysis")

	fmt.Println("\n🏆 HISTORICAL SIGNIFICANCE:")
	fmt.Println("   • Ends 41-year dominance of Dijkstra's algorithm")
	fmt.Println("   • Opens new frontiers in algorithmic research")
	fmt.Println("   • Demonstrates theoretical computer science practical impact")

	fmt.Println("\n" + strings.Repeat("=", 80))
	fmt.Println("Thank you for exploring this historic algorithmic breakthrough!")
	fmt.Println("🔬 For technical details, see: https://arxiv.org/abs/2504.17033")
	fmt.Println(strings.Repeat("=", 80))
}
