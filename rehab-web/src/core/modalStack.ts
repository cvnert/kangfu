const stack: symbol[] = [];
let previousOverflow = "";

export function openModal(id: symbol) {
  if (!stack.length) {
    previousOverflow = document.body.style.overflow;
    document.body.style.overflow = "hidden";
  }
  stack.push(id);
}

export function isTopModal(id: symbol) {
  return stack.at(-1) === id;
}

export function closeModal(id: symbol) {
  const index = stack.indexOf(id);
  if (index >= 0) stack.splice(index, 1);
  if (!stack.length) document.body.style.overflow = previousOverflow;
}
