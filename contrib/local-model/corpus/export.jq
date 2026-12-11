$job[0] as $source
| ($source.scene.set | capture("(?<path>doc/examples/system-book/[^\\\\]+[.]yaml)$").path) as $set
| ($source | {scene:{set:$set}, camera, film, renderer}
   + (if has("print") then {print} else {} end)
   + (if has("shortcuts") then {shortcuts} else {} end)) as $job_spec
| {
    id, group, split, source_job,
    reference: ($source.outputs.picture | capture("(?<path>frames/[^/]+/[^/]+[.]png)$").path),
    target:$job_spec,
    messages:[
      {role:"system",content:"Translate a Caprica System shot request into one JSON Slayer job spec. Use the source-controlled set and camera, with film, renderer and optional print or shortcuts. Use repository-relative scene paths. The launcher supplies the output location."},
      {role:"user",content:.prompt},
      {role:"assistant",content:($job_spec | tojson)}
    ]
  }
