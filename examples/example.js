function main() {
    let b = 123
    let c = 456
    startProcessing(b, c)
}

function startProcessing(b, c) {
    if (b < c) {
        return b
    }

    return c
}

function loop() {
    for (let i = 0; i < 100; i++) {
        if (i > 10) {
            console.log(i)
        }
        if (i === 19) {
           return i
        }
    }
}