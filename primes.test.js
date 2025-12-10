const { generatePrimes, isPrime } = require('./primes');

describe('Prime Number Generator - TDD Implementation', () => {

  describe('isPrime() helper function', () => {

    test('should return false for numbers less than 2', () => {
      expect(isPrime(0)).toBe(false);
      expect(isPrime(1)).toBe(false);
      expect(isPrime(-5)).toBe(false);
    });

    test('should return true for 2 (smallest prime)', () => {
      expect(isPrime(2)).toBe(true);
    });

    test('should return true for small prime numbers', () => {
      expect(isPrime(3)).toBe(true);
      expect(isPrime(5)).toBe(true);
      expect(isPrime(7)).toBe(true);
      expect(isPrime(11)).toBe(true);
    });

    test('should return false for composite numbers', () => {
      expect(isPrime(4)).toBe(false);
      expect(isPrime(6)).toBe(false);
      expect(isPrime(8)).toBe(false);
      expect(isPrime(9)).toBe(false);
      expect(isPrime(10)).toBe(false);
    });

    test('should handle larger prime numbers', () => {
      expect(isPrime(29)).toBe(true);
      expect(isPrime(31)).toBe(true);
      expect(isPrime(97)).toBe(true);
    });

    test('should return false for larger composite numbers', () => {
      expect(isPrime(100)).toBe(false);
      expect(isPrime(99)).toBe(false);
    });
  });

  describe('generatePrimes() main function', () => {

    test('should exist and be a function', () => {
      expect(typeof generatePrimes).toBe('function');
    });

    test('should return an array', () => {
      const result = generatePrimes(5);
      expect(Array.isArray(result)).toBe(true);
    });

    test('should generate first 10 prime numbers correctly', () => {
      const expected = [2, 3, 5, 7, 11, 13, 17, 19, 23, 29];
      expect(generatePrimes(10)).toEqual(expected);
    });

    test('should generate first 5 prime numbers', () => {
      const expected = [2, 3, 5, 7, 11];
      expect(generatePrimes(5)).toEqual(expected);
    });

    test('should return empty array for count of 0', () => {
      expect(generatePrimes(0)).toEqual([]);
    });

    test('should return single prime [2] for count of 1', () => {
      expect(generatePrimes(1)).toEqual([2]);
    });

    test('should handle negative count by returning empty array', () => {
      expect(generatePrimes(-5)).toEqual([]);
    });

    test('should generate first 15 primes for larger count', () => {
      const expected = [2, 3, 5, 7, 11, 13, 17, 19, 23, 29, 31, 37, 41, 43, 47];
      expect(generatePrimes(15)).toEqual(expected);
    });

    test('should return correct array length', () => {
      expect(generatePrimes(10)).toHaveLength(10);
      expect(generatePrimes(20)).toHaveLength(20);
    });
  });

  describe('Edge cases and validation', () => {

    test('should handle non-integer inputs gracefully', () => {
      expect(generatePrimes(5.7)).toEqual([2, 3, 5, 7, 11]);
    });

    test('should handle very large counts efficiently', () => {
      const result = generatePrimes(100);
      expect(result).toHaveLength(100);
      expect(result[0]).toBe(2);
      expect(result[99]).toBe(541); // 100th prime is 541
    });
  });
});
