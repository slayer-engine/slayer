# Run with -s over the imported examples.
($assessments | map(select(.accepted) | {key:.id,value:true}) | from_entries) as $passed
| map(select($passed[.id]))
| group_by(.messages[1].content)
| map(unique_by(.id))
| {
    conflicts: [
      .[] | select(length > 1) |
      {prompt: .[0].messages[1].content, examples: map({id,reference})}
    ],
    examples: [.[] | select(length == 1) | .[0]]
  }
