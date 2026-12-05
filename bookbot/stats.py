def get_word_count(document):
    words = document.split()
    return len(words)

# Returns a dictionary with every character and their frequency
def get_char_count(document):
    document = document.lower()

    chars = {}

    for character in document:
        if chars.get(character) is None:
            chars[character] = 0
        chars[character] += 1

    return(chars)