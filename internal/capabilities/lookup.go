package capabilities

// FindEntry returns the catalog entry with the given name and true if found.
func FindEntry(name string) (Entry, bool) {
  for _, e := range Catalog {
    if e.Name == name {
      return e, true
    }
  }
  return Entry{}, false
}
