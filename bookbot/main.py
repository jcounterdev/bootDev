import sys

from stats import get_word_count, get_char_count

def main():
    if len(sys.argv) < 2:
        print("Usage: python3 main.py <path_to_book>")
        sys.exit(1)
    file_path = sys.argv[1]
    file_contents = get_book_text(file_path)

    print_report(file_path, file_contents)

# Generates a report for the given document.
# Lists the number of words in the document and the frequency of letters from greatest to least.
def print_report(file_path, document):
    print("============ BOOKBOT ============")
    print(f"Analyzing book found at {file_path}...")
    print("----------- Word Count ----------")
    print(f"Found {get_word_count(document)} total words")
    print("--------- Character Count -------")

    char_dict = sort_dict(document)

    for char_entry in char_dict:
        print(f"{char_entry["name"]}: {char_entry["num"]}")

    print("============= END ===============")

# Takes a dictionary of single characters and returns a sorted list of dictionaries of characters for the frequency of the characters.
def sort_dict(document):
    char_count = get_char_count(document)

    char_list = []

    for char_entry in char_count:
        if char_entry.isalpha():
            char_list.append({"name": char_entry, "num": char_count[char_entry]})

    char_list.sort(reverse=True, key=sort_on)

    return char_list

# A function that takes a dictionary and returns the value of the "num" key
# This is how the `.sort()` method knows how to sort the list of dictionaries
def sort_on(dict):
    return dict["num"]

def get_book_text(path):
    with open(path) as f:
        return f.read()

main()