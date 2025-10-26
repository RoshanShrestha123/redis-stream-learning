const notification = document.getElementById("notification-wrapper");

document.addEventListener("load", () => {
  getNotification();
});

(function () {
  setInterval(() => {
    getNotification();
  }, 5000);
})();

function getNotification() {
  console.log("Checking notifications...");

  fetch("http://localhost:8000/notify")
    .then((res) => res.json())
    .then((data) => {
      if (Array.isArray(data?.data)) {
        notification.classList.add("red-dot");
      } else {
        notification.classList.remove("red-dot");
      }
    })
    .catch((err) => console.error(err));
}

function sendNotification() {
  fetch("http://localhost:8000");
}
