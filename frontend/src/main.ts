import {WeatherService} from "../bindings/changeme";

document.getElementById('btn')!.addEventListener('click', async () => {
    const result = await WeatherService.HelloWorld();
    document.getElementById('result')!.innerText = result;
});
