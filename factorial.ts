const factorialCalc = (n: number): number => {
    if (n <= 1) return 1
    return n * factorialCalc(n -1)
} 

const mainCalc = (n: number): number => {
    const factorial = factorialCalc(n)
    const denominator = Math.pow(2, n)
    return Math.ceil(factorial / denominator)
}

console.log(mainCalc(5))