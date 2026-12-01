---computes the solution do advent of code 2026 day 1
---@param file string the file path to the input data
---@param order 'asc'|'desc' sorting order for ids
---@return integer solution value to the puzzle
local function main(file, order)
	local values = {}
	for line in io.lines(file) do
		local num = tonumber(line)
		values[num] = (values[num] or 0) + 1
	end

	local all = {}
	for id, count in pairs(values) do
		table.insert(all, { id = id, count = count })
	end

	table.sort(all, function(a, b)
		if order == 'desc' then
			return a.count > b.count
		else
			return a.count < b.count
		end
	end)


	local solution = 1
	for idx, v in ipairs(all) do
		if idx <= 3 then
			solution = solution * v.id
		else
			return solution
		end
	end
	return -1
end

local sol = main("input.txt", false)
print(sol)
