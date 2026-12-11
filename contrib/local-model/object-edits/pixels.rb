# Compare two uncompressed 24-bit BMP files supplied on stdin as paths in JSON.
require "json"

def centres(file)
  bytes = File.binread(file)
  width, height = bytes.byteslice(18,8).unpack("l<l<")
  offset = bytes.byteslice(10,4).unpack1("V")
  bits = bytes.byteslice(28,2).unpack1("v")
  raise ArgumentError, "Expected uncompressed RGB BMP" unless bits == 24 && width > 0 && height != 0 &&
    bytes.byteslice(30,4).unpack1("V").zero?
  stride = (width * 3 + 3) & ~3
  totals = {"red"=>[0,0], "blue"=>[0,0]}
  height.abs.times do |y|
    width.times do |x|
      b, g, r = bytes.byteslice(offset + stride * y + 3 * x, 3).unpack("CCC")
      colour = if r > 80 && r > 2 * g && r > 2 * b then "red"
               elsif b > 80 && b > 2 * r && b > 2 * g then "blue"
               end
      if colour
        total = totals.fetch(colour)
        total[0] += x
        total[1] += 1
      end
    end
  end
  totals.transform_values do |sum, count|
    raise ArgumentError, "No pixels for object" if count.zero?
    sum.fdiv(count)
  end
end

before, after, moving, direction = JSON.parse(STDIN.read)
first, last = centres(before), centres(after)
delta = last.to_h { |colour, value| [colour,(value - first.fetch(colour)).round(3)] }
other = (delta.keys - [moving]).fetch(0)
shift = delta.fetch(moving)
pass = (direction == "left" ? shift < -2 : shift > 2) && delta.fetch(other).abs < 0.5
puts JSON.generate(before:first, after:last, delta:delta, pass:pass)
exit(pass ? 0 : 1)
