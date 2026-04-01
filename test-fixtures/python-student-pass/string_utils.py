class StringUtils:
    def reverse(self, s: str) -> str:
        return s[::-1]

    def is_palindrome(self, s: str) -> bool:
        return s == s[::-1]

    def count_vowels(self, s: str) -> int:
        return sum(1 for c in s.lower() if c in "aeiou")
